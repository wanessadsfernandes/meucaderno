package ia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"meucaderno/backend/estudo"
)

// servidorFalso faz o papel da API da Anthropic, sem gastar com a API de verdade. Devolve um
// cliente apontado para ele e ponteiros para o corpo e os cabeçalhos do último pedido.
func servidorFalso(t *testing.T, responder func(w http.ResponseWriter)) (*Cliente, *map[string]any, *http.Header) {
	t.Helper()
	t.Setenv("ANTHROPIC_API_KEY", "chave-de-teste")
	pedido := map[string]any{}
	cabecalhos := http.Header{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		corpo, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(corpo, &pedido)
		cabecalhos = r.Header.Clone()
		responder(w)
	}))
	t.Cleanup(srv.Close)
	c := Novo("claude-opus-5-5", "claude-opus-5-5", option.WithBaseURL(srv.URL), option.WithMaxRetries(0))
	return c, &pedido, &cabecalhos
}

// emStreaming responde como a API em streaming (SSE): um evento por linha "data".
func emStreaming(eventos ...string) func(w http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "text/event-stream")
		for _, e := range eventos {
			var tipo struct{ Type string }
			json.Unmarshal([]byte(e), &tipo)
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", tipo.Type, e)
		}
	}
}

// respostaJSON é a resposta de um pedido de JSON: o texto num bloco só e o motivo da parada.
func respostaJSON(texto, stopReason string) func(w http.ResponseWriter) {
	delta, _ := json.Marshal(map[string]any{"type": "content_block_delta", "index": 0,
		"delta": map[string]any{"type": "text_delta", "text": texto}})
	return emStreaming(
		`{"type":"message_start","message":{"id":"m","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"stop_reason":null,"usage":{"input_tokens":1,"output_tokens":0}}}`,
		`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
		string(delta),
		`{"type":"content_block_stop","index":0}`,
		`{"type":"message_delta","delta":{"stop_reason":"`+stopReason+`"},"usage":{"output_tokens":1}}`,
		`{"type":"message_stop"}`,
	)
}

func TestCriarAulaPedidoEResposta(t *testing.T) {
	aulaJSON := `{"area":"Redes","icone":"redes","topico":"Subnetting IPv4","aula":"Texto",
		"cards":[{"tipo":"multipla","pergunta":"P1","contexto":"","resposta":"R","opcoes":["a","b","c","d"],"correta":1,"explicacao":"E","nivel":1},
		         {"tipo":"multipla","pergunta":"P2","contexto":"","resposta":"R","opcoes":["a"],"correta":3,"explicacao":"","nivel":9},
		         {"tipo":"flash","pergunta":"  ","contexto":"","resposta":"R","opcoes":[],"correta":-1,"explicacao":"","nivel":1}]}`
	c, pedido, cab := servidorFalso(t, respostaJSON(aulaJSON, "end_turn"))

	aula, err := c.CriarAula(context.Background(), "subnetting", []string{"Inglês"}, "")
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	// resposta lida e limpa
	if aula.Topico != "Subnetting IPv4" || len(aula.Cards) != 2 {
		t.Fatalf("aula lida errado: %+v", aula)
	}
	if aula.Cards[1].Tipo != "flash" || aula.Cards[1].Nivel != 5 {
		t.Errorf("múltipla inválida devia virar flash com nível 5, veio %+v", aula.Cards[1])
	}

	// pedido enviado
	p := *pedido
	if !strings.Contains(cab.Get("Anthropic-Beta"), "server-side-fallback-2026-07-01") || p["fallbacks"] != "default" {
		t.Errorf("fallback não foi enviado: beta=%q fallbacks=%v", cab.Get("Anthropic-Beta"), p["fallbacks"])
	}
	saida := p["output_config"].(map[string]any)
	if saida["effort"] != "medium" {
		t.Errorf("effort = %v", saida["effort"])
	}
	esquema, _ := json.MarshalIndent(saida["format"], "", "  ")
	for _, esperado := range []string{`"json_schema"`, `"additionalProperties": false`, `"seguranca"`, `"multipla"`, `"required"`} {
		if !strings.Contains(string(esquema), esperado) {
			t.Errorf("esquema sem %s:\n%s", esperado, esquema)
		}
	}
	t.Logf("esquema enviado:\n%s", esquema)
}

func TestRecusaEFaltaDeChave(t *testing.T) {
	c, _, _ := servidorFalso(t, respostaJSON("não", "refusal"))
	_, err := c.SugerirTrilha(context.Background(), "linux", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "não quis responder") {
		t.Errorf("recusa devia virar mensagem clara, veio %v", err)
	}

	t.Setenv("ANTHROPIC_API_KEY", "")
	_, err = c.SugerirTrilha(context.Background(), "linux", nil, nil)
	if err == nil || !strings.Contains(err.Error(), ".env") {
		t.Errorf("sem chave devia pedir o .env, veio %v", err)
	}
}

func TestErroDaAPI(t *testing.T) {
	c, _, _ := servidorFalso(t, func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(401)
		w.Write([]byte(`{"type":"error","error":{"type":"authentication_error","message":"invalid x-api-key"}}`))
	})
	_, err := c.Corrigir(context.Background(), &estudo.Card{Pergunta: "p"}, "r")
	if err == nil || !strings.Contains(err.Error(), "inválida") {
		t.Errorf("401 devia dizer chave inválida, veio %v", err)
	}
}

// Sem servidor do outro lado (como sem internet): o erro tem que vir marcado SemConexao.
func TestSemConexao(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "chave-de-teste")
	srv := httptest.NewServer(http.NotFoundHandler())
	endereco := srv.URL
	srv.Close() // fecha antes de usar: a conexão vai ser recusada
	c := Novo("claude-opus-5-5", "claude-opus-5-5", option.WithBaseURL(endereco), option.WithMaxRetries(0))
	_, err := c.Corrigir(context.Background(), &estudo.Card{Pergunta: "p"}, "r")
	var e *Erro
	if !errors.As(err, &e) || !e.SemConexao {
		t.Errorf("queria *Erro com SemConexao, veio %#v", err)
	}
}

func TestChatEmStreaming(t *testing.T) {
	c, pedido, _ := servidorFalso(t, emStreaming(
		`{"type":"message_start","message":{"id":"m","type":"message","role":"assistant","model":"claude-opus-5-5","content":[],"stop_reason":null,"usage":{"input_tokens":1,"output_tokens":0}}}`,
		`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Olá, "}}`,
		`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"mundo."}}`,
		`{"type":"content_block_stop","index":0}`,
		`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"output_tokens":3}}`,
		`{"type":"message_stop"}`,
	))
	var recebido strings.Builder
	card := &estudo.Card{Topico: "DNS", Area: "Redes", Pergunta: "O que é DNS?", Resposta: "Nomes para IPs"}
	err := c.ResponderChat(context.Background(), []MensagemChat{{"eu", "oi"}, {"ia", "olá"}, {"eu", "e o DNS?"}}, card,
		func(pedaco string) { recebido.WriteString(pedaco) })
	if err != nil {
		t.Fatal(err)
	}
	if recebido.String() != "Olá, mundo." {
		t.Errorf("texto recebido = %q", recebido.String())
	}
	msgs := (*pedido)["messages"].([]any)
	if len(msgs) != 3 || msgs[1].(map[string]any)["role"] != "assistant" {
		t.Errorf("histórico enviado errado: %v", msgs)
	}
	if (*pedido)["stream"] != true || !strings.Contains(fmt.Sprint((*pedido)["system"]), "O que é DNS?") {
		t.Errorf("faltou stream ou o card no sistema: %v", *pedido)
	}
}
