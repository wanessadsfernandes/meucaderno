package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"meucaderno/backend/estudo"
)

type respostaPainel struct {
	Preparacao *estudo.PainelPreparacao `json:"preparacao"`
}

// esperarPreparo espera a IA (falsa) terminar as perguntas em segundo plano.
func esperarPreparo(c cliente) *estudo.PainelPreparacao {
	c.t.Helper()
	for range 200 {
		p := pedirOK[respostaPainel](c, "GET", "/api/preparacao", nil).Preparacao
		preparando := false
		for _, a := range p.Assuntos {
			preparando = preparando || a.Preparando
		}
		if !preparando {
			return p
		}
		time.Sleep(20 * time.Millisecond)
	}
	c.t.Fatal("o preparo dos assuntos não terminou")
	return nil
}

func TestPreparacaoAPI(t *testing.T) {
	c := novoCliente(t)
	existente := pedirOK[estudo.Topico](c, "POST", "/api/aprender", map[string]string{"assunto": "Python"})

	c.status("GET", "/api/preparacao", nil, 200)
	sugestao := pedirOK[struct {
		Assuntos []assuntoPedido `json:"assuntos"`
	}](c, "POST", "/api/preparacao/sugerir", map[string]string{"vaga": "Engenharia de IA"})
	if len(sugestao.Assuntos) != 2 || sugestao.Assuntos[1].TopicoID != existente.ID || sugestao.Assuntos[0].TopicoID != 0 {
		t.Fatalf("sugestão: %+v", sugestao.Assuntos)
	}

	data := time.Now().AddDate(0, 0, 10).Format("2006-01-02")
	criar := map[string]any{"vaga": "Engenharia de IA", "empresa": "MJV", "data_entrevista": data, "assuntos": sugestao.Assuntos}
	c.status("POST", "/api/preparacao", map[string]any{"vaga": "IA", "data_entrevista": "2020-01-01", "assuntos": sugestao.Assuntos}, 422)
	c.status("POST", "/api/preparacao", criar, 200)
	c.status("POST", "/api/preparacao", criar, 409)

	painel := esperarPreparo(c)
	if len(painel.Assuntos) != 2 || painel.Empresa != "MJV" || painel.Perguntas != 5+estudo.PerguntasPorAssunto*2+5 {
		t.Fatalf("assuntos com aula e perguntas de entrevista: %+v", painel)
	}

	// Editar: data, vaga, empresa e descrição mudam; data inválida e empresa longa demais são recusadas.
	novaData := time.Now().AddDate(0, 0, 13).Format("2006-01-02")
	c.status("PATCH", "/api/preparacao", map[string]string{"vaga": "IA", "data_entrevista": "2020-01-01"}, 422)
	c.status("PATCH", "/api/preparacao", map[string]string{"vaga": "IA", "empresa": strings.Repeat("x", 81), "data_entrevista": novaData}, 422)
	c.status("PATCH", "/api/preparacao", map[string]string{"vaga": "Engenharia de agentes", "empresa": "MJV Tech", "data_entrevista": novaData, "descricao_vaga": "LLMs em produção"}, 200)
	if p := esperarPreparo(c); p.Vaga != "Engenharia de agentes" || p.Empresa != "MJV Tech" || p.DataEntrevista != novaData || p.DescricaoVaga != "LLMs em produção" || p.Faltam != 13 {
		t.Fatalf("depois de editar: %+v", p.Preparacao)
	}

	rodada := pedirOK[struct {
		Cards      []estudo.Card     `json:"cards"`
		Composicao estudo.Composicao `json:"composicao"`
	}](c, "POST", "/api/preparacao/rodada", map[string]bool{"so_fracos": false})
	if len(rodada.Cards) != estudo.TamanhoRodada || rodada.Composicao.Novas != estudo.TamanhoRodada {
		t.Fatalf("rodada: %+v", rodada.Composicao)
	}
	c.status("POST", fmt.Sprintf("/api/cards/%d/avaliar", rodada.Cards[0].ID),
		map[string]any{"nota": 3, "sessao": map[string]string{"id": "rodada-1", "tipo": "preparacao"}}, 200)
	// Pausada, a rodada continua de onde parou: nada de rodada nova.
	resto := pedirOK[struct {
		Cards []estudo.Card `json:"cards"`
	}](c, "POST", "/api/preparacao/rodada", map[string]bool{"so_fracos": true})
	if len(resto.Cards) != estudo.TamanhoRodada-1 || resto.Cards[0].ID != rodada.Cards[1].ID {
		t.Fatalf("rodada pausada: %d cards", len(resto.Cards))
	}

	anexar := func(campos map[string]string) {
		var corpo bytes.Buffer
		form := multipart.NewWriter(&corpo)
		for k, v := range campos {
			form.WriteField(k, v)
		}
		form.Close()
		req := httptest.NewRequest("POST", "/api/preparacao/materiais", &corpo)
		req.Header.Set("Content-Type", form.FormDataContentType())
		rec := httptest.NewRecorder()
		c.handler.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("material: %d %s", rec.Code, rec.Body)
		}
	}
	// Material: uma pergunta cai no primeiro assunto e outra cria um assunto novo.
	anexar(map[string]string{"texto": "Lista de perguntas da entrevista de IA", "modo": "extrair", "quantidade": "0"})
	painel = esperarPreparo(c)
	if len(painel.Assuntos) != 3 || len(painel.Materiais) != 1 || painel.Materiais[0].Perguntas != 2 {
		t.Fatalf("depois do material: %d assuntos, materiais %+v", len(painel.Assuntos), painel.Materiais)
	}
	// Com o assunto escolhido, as duas vão para ele: nenhum assunto novo.
	escolhido := painel.Assuntos[1]
	anexar(map[string]string{"texto": "Mais perguntas da entrevista de IA", "modo": "extrair", "quantidade": "0",
		"topico_id": strconv.FormatInt(escolhido.ID, 10)})
	painel = esperarPreparo(c)
	i := slices.IndexFunc(painel.Assuntos, func(a estudo.AssuntoPreparacao) bool { return a.ID == escolhido.ID })
	if len(painel.Assuntos) != 3 || painel.Assuntos[i].Perguntas != escolhido.Perguntas+2 {
		t.Fatalf("material com assunto escolhido: %d assuntos, %+v", len(painel.Assuntos), painel.Assuntos[i])
	}

	// Simulado de 5: a IA falsa aprofunda sempre que pode.
	sim := pedirOK[estudo.Simulado](c, "POST", "/api/preparacao/simulados", map[string]int{"total": 5})
	if again := pedirOK[estudo.Simulado](c, "POST", "/api/preparacao/simulados", map[string]int{"total": 5}); again.ID != sim.ID {
		t.Fatal("com um simulado aberto, começar devolve o mesmo")
	}
	responder := fmt.Sprintf("/api/preparacao/simulados/%d/responder", sim.ID)
	c.status("POST", responder, map[string]string{"texto": ""}, 422)
	sim = pedirOK[estudo.Simulado](c, "POST", responder, map[string]any{"texto": "minha resposta", "falada": true})
	if ultima := sim.Falas[len(sim.Falas)-1]; !ultima.Aprofundamento || ultima.Pergunta != 1 || !sim.Falas[1].Falada {
		t.Fatalf("depois da 1ª resposta: %+v", sim.Falas)
	}
	sim = pedirOK[estudo.Simulado](c, "POST", responder, map[string]any{"nao_sei": true})
	if ultima := sim.Falas[len(sim.Falas)-1]; ultima.Aprofundamento || ultima.Pergunta != 2 {
		t.Fatalf("depois do seguimento vem a pergunta 2: %+v", sim.Falas)
	}

	encerrar := fmt.Sprintf("/api/preparacao/simulados/%d/encerrar", sim.ID)
	sim = pedirOK[estudo.Simulado](c, "POST", encerrar, nil)
	if !sim.Encerrado || sim.Feedback == nil || len(sim.Feedback.Itens) != 1 || sim.Feedback.Cards != 1 || len(sim.Feedback.Geral.Fortes) != 1 {
		t.Fatalf("feedback só da pergunta respondida: %+v", sim.Feedback)
	}
	// A 1ª pergunta é a apresentação: a entrevistadora fala pela empresa e a resposta vai para o assunto comportamental.
	if sim.Falas[0].Texto != "fala 0 na MJV Tech, 0 já feitas" || sim.Feedback.Itens[0].Topico != estudo.NomeComportamental {
		t.Fatalf("apresentação: fala %q, assunto %q", sim.Falas[0].Texto, sim.Feedback.Itens[0].Topico)
	}
	c.status("POST", responder, map[string]string{"texto": "tarde demais"}, 409)

	// O segundo simulado recebe as perguntas principais do primeiro (a 2ª; a apresentação fica de fora).
	outro := pedirOK[estudo.Simulado](c, "POST", "/api/preparacao/simulados", map[string]int{"total": 8})
	if outro.Falas[0].Texto != "fala 0 na MJV Tech, 1 já feitas" {
		t.Fatalf("segundo simulado sem as perguntas do primeiro: %q", outro.Falas[0].Texto)
	}
	c.status("POST", fmt.Sprintf("/api/preparacao/simulados/%d/encerrar", outro.ID), nil, 422)
	c.status("DELETE", fmt.Sprintf("/api/preparacao/simulados/%d", outro.ID), nil, 200)

	painel = pedirOK[respostaPainel](c, "GET", "/api/preparacao", nil).Preparacao
	aberta := painel.RodadaAberta
	if painel.Rodadas != 0 || aberta == nil || aberta.Total != estudo.TamanhoRodada || aberta.Feitas != 1 || aberta.Faltam.Total != estudo.TamanhoRodada-1 {
		t.Fatalf("painel no fim: rodadas %d, aberta %+v", painel.Rodadas, aberta)
	}
	if len(painel.Simulados) != 1 || painel.SimuladoAberto != nil {
		t.Fatalf("painel no fim: simulados %+v", painel.Simulados)
	}
	i = slices.IndexFunc(painel.Assuntos, func(a estudo.AssuntoPreparacao) bool { return a.Nome == estudo.NomeComportamental })
	if i < 0 || painel.Assuntos[i].Perguntas != 1 || painel.Assuntos[i].Area != "Carreira" {
		t.Fatalf("assunto comportamental no painel: %+v", painel.Assuntos)
	}

	// Se a IA falha, a preparação não é encerrada.
	if anteriores := pedirOK[map[string][]estudo.PreparacaoAnterior](c, "GET", "/api/preparacoes", nil); len(anteriores["anteriores"]) != 0 {
		t.Fatalf("anteriores antes de encerrar: %+v", anteriores)
	}
	vaga := map[string]string{"vaga": "Engenharia de agentes", "empresa": "MJV Tech", "data_entrevista": novaData, "descricao_vaga": "falhe"}
	c.status("PATCH", "/api/preparacao", vaga, 200)
	c.status("POST", "/api/preparacao/encerrar", nil, 502)
	if p := pedirOK[respostaPainel](c, "GET", "/api/preparacao", nil).Preparacao; p == nil {
		t.Fatal("a preparação foi encerrada sem a análise")
	}
	vaga["descricao_vaga"] = "LLMs em produção"
	c.status("PATCH", "/api/preparacao", vaga, 200)

	analise := pedirOK[estudo.AnalisePreparacao](c, "POST", "/api/preparacao/encerrar", nil)
	if analise.Sintese.Resumo != "1 simulados na MJV Tech" || len(analise.Simulados) != 1 || len(analise.Assuntos) != len(painel.Assuntos) || analise.EncerradaEm == "" {
		t.Fatalf("análise: %+v", analise)
	}
	c.status("POST", "/api/preparacao/encerrar", nil, 404)
	anteriores := pedirOK[map[string][]estudo.PreparacaoAnterior](c, "GET", "/api/preparacoes", nil)["anteriores"]
	if len(anteriores) != 1 || anteriores[0].Prontidao == nil || *anteriores[0].Prontidao != analise.Prontidao {
		t.Fatalf("anteriores: %+v", anteriores)
	}
	reaberta := pedirOK[estudo.AnalisePreparacao](c, "GET", fmt.Sprintf("/api/preparacoes/%d/analise", anteriores[0].ID), nil)
	if reaberta.Sintese.Resumo != analise.Sintese.Resumo || reaberta.Prontidao != analise.Prontidao {
		t.Fatalf("análise reaberta: %+v", reaberta)
	}
	c.status("GET", "/api/preparacoes/999/analise", nil, 404)
	var vazio map[string]any
	_, b := c.pedir("GET", "/api/preparacao", nil)
	if json.Unmarshal(b, &vazio); vazio["preparacao"] != nil {
		t.Fatalf("depois de encerrar: %s", b)
	}
	c.status("POST", "/api/preparacao/rodada", map[string]bool{}, 404)
}
