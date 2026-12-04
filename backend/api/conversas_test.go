package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"meucaderno/backend/estudo"
)

// perguntarNoChat manda uma pergunta ao chat e devolve os ids dos cabeçalhos e o texto.
func perguntarNoChat(t *testing.T, c cliente, conversaID int64, falas ...string) (conversa, mensagem int64, texto string) {
	t.Helper()
	var mensagens []map[string]string
	for i, f := range falas { // falas alternadas: eu, ia, eu, ia, ..., eu
		papel := "eu"
		if i%2 == 1 {
			papel = "ia"
		}
		mensagens = append(mensagens, map[string]string{"papel": papel, "texto": f})
	}
	corpo, _ := json.Marshal(map[string]any{"mensagens": mensagens, "conversa_id": conversaID})
	rec := httptest.NewRecorder()
	c.handler.ServeHTTP(rec, httptest.NewRequest("POST", "/api/chat", bytes.NewReader(corpo)))
	if rec.Code != 200 {
		t.Fatalf("chat: status %d: %s", rec.Code, rec.Body)
	}
	conversa, _ = strconv.ParseInt(rec.Header().Get("X-Conversa-Id"), 10, 64)
	mensagem, _ = strconv.ParseInt(rec.Header().Get("X-Mensagem-Id"), 10, 64)
	if conversa == 0 || mensagem == 0 {
		t.Fatalf("faltaram os cabeçalhos com os ids: %v", rec.Header())
	}
	return conversa, mensagem, rec.Body.String()
}

type listaDeConversas struct {
	Conversas []estudo.ConversaResumo `json:"conversas"`
}

func TestHistoricoDoChat(t *testing.T) {
	c := novoCliente(t)

	// Primeira pergunta: cria a conversa. A segunda, com o mesmo id, continua a mesma conversa.
	conv, msg1, texto := perguntarNoChat(t, c, 0, "O que é DNS?")
	if texto != "Olá, isto é **markdown**." {
		t.Fatalf("texto do chat: %q", texto)
	}
	conv2, _, _ := perguntarNoChat(t, c, conv, "O que é DNS?", texto, "E o TTL?")
	if conv2 != conv {
		t.Fatalf("a segunda pergunta abriu outra conversa: %d != %d", conv2, conv)
	}
	// Uma resposta que falhou no meio guarda só a parte escrita, sem a mensagem de erro.
	outra, _, _ := perguntarNoChat(t, c, 0, "falhe")

	// Os cards gerados pela primeira resposta ficam ligados a ela.
	cards := pedirOK[listaDeCards](c, "POST", "/api/chat/cards",
		map[string]any{"pergunta": "O que é DNS?", "resposta": texto, "mensagem_id": msg1}).Cards
	if len(cards) != 3 {
		t.Fatalf("cards do chat: %d", len(cards))
	}

	lista := pedirOK[listaDeConversas](c, "GET", "/api/conversas", nil).Conversas
	if len(lista) != 2 || lista[0].ID != outra || lista[1].ID != conv {
		t.Fatalf("lista (a mais recente primeiro): %+v", lista)
	}
	if l := lista[1]; l.Titulo != "O que é DNS?" || l.Perguntas != 2 || l.Cards != 3 || l.Topico != "" || l.Slot != nil {
		t.Errorf("resumo da conversa: %+v", l)
	}

	// Busca no título e no texto das falas.
	for busca, quer := range map[string]int{"ttl": 1, "markdown": 1, "nada disso": 0, "100%": 0} {
		got := pedirOK[listaDeConversas](c, "GET", "/api/conversas?busca="+url.QueryEscape(busca), nil).Conversas
		if len(got) != quer {
			t.Errorf("busca %q: %d conversas, queria %d", busca, len(got), quer)
		}
	}

	// Reabrir: as falas em ordem, com os cards na resposta certa.
	type conversa struct {
		estudo.ConversaResumo
		Mensagens []estudo.MensagemSalva `json:"mensagens"`
	}
	aberta := pedirOK[conversa](c, "GET", fmt.Sprintf("/api/conversas/%d", conv), nil)
	if len(aberta.Mensagens) != 4 || aberta.Mensagens[0].Papel != "eu" || aberta.Mensagens[3].Texto != texto {
		t.Fatalf("falas: %+v", aberta.Mensagens)
	}
	if len(aberta.Mensagens[1].Cards) != 3 || len(aberta.Mensagens[3].Cards) != 0 {
		t.Errorf("cards por resposta: %d e %d", len(aberta.Mensagens[1].Cards), len(aberta.Mensagens[3].Cards))
	}
	falhou := pedirOK[conversa](c, "GET", fmt.Sprintf("/api/conversas/%d", outra), nil)
	if len(falhou.Mensagens) != 2 || falhou.Mensagens[1].Texto != "Parcial" {
		t.Errorf("resposta que falhou devia guardar só \"Parcial\": %+v", falhou.Mensagens)
	}

	// Excluir um card tira ele da contagem; apagar a conversa não apaga os outros cards.
	pedirOK[map[string]bool](c, "POST", "/api/cards/excluir", map[string][]int64{"ids": {cards[0].ID}})
	if l := pedirOK[listaDeConversas](c, "GET", "/api/conversas", nil).Conversas; l[1].Cards != 2 {
		t.Errorf("depois de excluir um card, a conversa devia contar 2: %+v", l[1])
	}
	pedirOK[map[string]bool](c, "DELETE", fmt.Sprintf("/api/conversas/%d", conv), nil)
	c.status("GET", fmt.Sprintf("/api/conversas/%d", conv), nil, 404)
	c.status("DELETE", fmt.Sprintf("/api/conversas/%d", conv), nil, 404)
	for _, card := range cards[1:] {
		c.status("PATCH", fmt.Sprintf("/api/cards/%d", card.ID), map[string]string{"pergunta": "ainda existe?", "resposta": "sim"}, 200)
	}

	// Continuar uma conversa apagada: 404, sem gravar nada.
	c.status("POST", "/api/chat", map[string]any{"mensagens": []map[string]string{{"papel": "eu", "texto": "oi"}}, "conversa_id": conv}, 404)
}
