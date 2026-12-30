package api

// Teste do app inteiro pela API, com um banco temporário e uma IA falsa. Segue o uso real
// (aprender, revisar, subir de nível, chat, trilha, desempenho): se este passa, o frontend
// recebe o que espera.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"meucaderno/backend/estudo"
	"meucaderno/backend/ia"
)

// iaFalsa responde na hora, sem rede. Os assuntos "falhe" e "sem internet" simulam erros da IA.
type iaFalsa struct{}

func cardFalso(tipo string, nivel, n int) estudo.CardNovo {
	c := estudo.CardNovo{Tipo: tipo, Pergunta: fmt.Sprintf("Pergunta %s %d #%d", tipo, nivel, n),
		Resposta: "Resposta", Explicacao: "Porque sim.", Nivel: nivel, Correta: -1}
	if tipo == "multipla" {
		c.Opcoes, c.Correta = []string{"a", "b", "c", "d"}, 1
	}
	limpo, _ := c.Limpo(nivel)
	return limpo
}

func (iaFalsa) CriarAula(_ context.Context, assunto string, _ []string, areaFixa string) (*ia.Aula, error) {
	if assunto == "falhe" {
		return nil, &ia.Erro{Msg: "A IA está sobrecarregada agora."}
	}
	if assunto == "sem internet" {
		return nil, &ia.Erro{Msg: "Sem conexão com a IA.", SemConexao: true}
	}
	area := areaFixa
	if area == "" {
		area = "Redes"
	}
	aula := &ia.Aula{Area: area, Icone: "redes", Topico: assunto, Aula: "### Ideia\nTexto."}
	for i := range 5 {
		tipo := "flash"
		if i%2 == 1 {
			tipo = "multipla"
		}
		aula.Cards = append(aula.Cards, cardFalso(tipo, 1, i))
	}
	return aula, nil
}

func (iaFalsa) SugerirTrilha(context.Context, string, []string, []string) (*ia.Trilha, error) {
	return &ia.Trilha{Area: "Linux", Icone: "terminal", Itens: []ia.ItemTrilha{
		{Nome: "Permissões", Descricao: "chmod"}, {Nome: "Processos", Descricao: "ps, kill"}}}, nil
}

func (iaFalsa) GerarDesafios(_ context.Context, _, _ string, nivel int, existentes []string, quantidade int) ([]estudo.CardNovo, error) {
	var cards []estudo.CardNovo
	for i := range quantidade {
		cards = append(cards, cardFalso("aberta", nivel, len(existentes)+i))
	}
	return cards, nil
}

func (iaFalsa) Corrigir(context.Context, *estudo.Card, string) (*ia.Correcao, error) {
	return &ia.Correcao{NotaSugerida: 2, Veredito: "Quase lá.", Resumo: "x",
		Pontos: []ia.Ponto{{Tipo: "erro", Texto: "faltou"}}, RespostaCorrigida: "y"}, nil
}

func (iaFalsa) CardsDoChat(context.Context, string, string, []estudo.TopicoResumido, *estudo.Card) (*ia.CardsChat, error) {
	dados := &ia.CardsChat{TopicoID: -1, NovoTopico: ia.NovoTopico{Nome: "DNS", Area: "Redes", Icone: "redes"}}
	for i := range 3 {
		dados.Cards = append(dados.Cards, cardFalso("flash", 1, 90+i))
	}
	return dados, nil
}

func (iaFalsa) CardsDoMaterial(_ context.Context, p ia.PedidoMaterial, _ []string, _ []estudo.TopicoResumido) (*ia.CardsMaterial, error) {
	if strings.Contains(p.Texto, "vazio") {
		return &ia.CardsMaterial{Area: "Linux", Topico: "Nada"}, nil
	}
	res := &ia.CardsMaterial{Area: "Linux", Icone: "terminal", Topico: "Permissões"}
	if p.Topico != "" {
		res.Topico = p.Topico
	}
	for i := range p.Quantidade {
		res.Cards = append(res.Cards, cardFalso(p.Tipos[i%len(p.Tipos)], max(1, p.Nivel), 200+i))
	}
	return res, nil
}

func (iaFalsa) SugerirAssuntos(_ context.Context, _, _ string, _ []string, topicos []estudo.TopicoResumido) ([]ia.AssuntoSugerido, error) {
	sugeridos := []ia.AssuntoSugerido{{Nome: "RAG", Area: "IA", Icone: "codigo", TopicoID: -1}}
	for _, t := range topicos {
		sugeridos = append(sugeridos, ia.AssuntoSugerido{Nome: t.Nome, Area: t.Area, TopicoID: t.ID})
	}
	return sugeridos, nil
}

func (iaFalsa) PerguntasEntrevista(_ context.Context, topico, _ string, nivel int, _, _ string, existentes []string, quantidade int) ([]estudo.CardNovo, error) {
	cards := make([]estudo.CardNovo, quantidade)
	for i := range cards {
		cards[i] = estudo.CardNovo{Tipo: "aberta", Pergunta: fmt.Sprintf("Entrevista %s %d", topico, len(existentes)+i),
			Resposta: "r", Nivel: nivel, Correta: -1}
	}
	return cards, nil
}

func (iaFalsa) PerguntasDoMaterial(_ context.Context, p ia.PedidoMaterialEntrevista, assuntos []estudo.TopicoResumido) ([]ia.PerguntaMaterial, error) {
	card := estudo.CardNovo{Tipo: "flash", Pergunta: "Do material", Resposta: "r", Nivel: 2, Correta: -1}
	perguntas := []ia.PerguntaMaterial{{TopicoID: -1, NovoAssunto: ia.NovoTopico{Nome: "Novo do material", Area: "IA"}, Card: card}}
	if len(assuntos) > 0 {
		perguntas = append(perguntas, ia.PerguntaMaterial{TopicoID: assuntos[0].ID, Card: card})
	}
	return perguntas, nil
}

func (iaFalsa) FalaEntrevistadora(_ context.Context, p ia.PedidoSimulado, podeAprofundar, ultima bool) (*ia.FalaIA, error) {
	// Aprofunda sempre que pode: o teste vê o seguimento e depois a próxima pergunta.
	return &ia.FalaIA{Aprofundar: podeAprofundar, Texto: fmt.Sprintf("fala %d na %s, %d já feitas", len(p.Falas), p.Empresa, len(p.JaFeitas))}, nil
}

func (iaFalsa) FeedbackSimulado(_ context.Context, p ia.PedidoSimulado) (*ia.RetornoSimulado, error) {
	itens := []ia.ItemFeedback{}
	for _, f := range p.Falas {
		if f.Papel == "entrevistadora" && !f.Aprofundamento {
			itens = append(itens, ia.ItemFeedback{Pergunta: f.Pergunta, Classe: "fraco", TopicoID: p.Assuntos[0].ID,
				Cards: []estudo.CardNovo{{Tipo: "flash", Pergunta: "Lacuna", Resposta: "r", Nivel: 1, Correta: -1}}})
		}
	}
	return &ia.RetornoSimulado{Geral: estudo.AvaliacaoGeral{Fortes: []string{"Clara"}, Melhorar: []string{"Dar exemplos"}}, Itens: itens}, nil
}

func (iaFalsa) AnalisePreparacao(_ context.Context, p ia.PedidoAnalise) (*estudo.SinteseAnalise, error) {
	if p.DescricaoVaga == "falhe" {
		return nil, &ia.Erro{Msg: "caiu"}
	}
	return &estudo.SinteseAnalise{Resumo: fmt.Sprintf("%d simulados na %s", len(p.Simulados), p.Numeros.Empresa)}, nil
}

func (iaFalsa) ResponderChat(_ context.Context, mensagens []ia.MensagemChat, _ *estudo.Card, escrever func(string)) error {
	if mensagens[len(mensagens)-1].Texto == "falhe" {
		escrever("Parcial")
		return &ia.Erro{Msg: "caiu"}
	}
	for _, parte := range []string{"Olá, ", "isto é ", "**markdown**."} {
		escrever(parte)
	}
	return nil
}

type cliente struct {
	t       *testing.T
	handler http.Handler
}

// pedir faz a requisição direto no handler (sem rede) e devolve status e corpo.
func (c cliente) pedir(metodo, caminho string, corpo any) (int, []byte) {
	c.t.Helper()
	var leitor *bytes.Reader
	if corpo != nil {
		b, _ := json.Marshal(corpo)
		leitor = bytes.NewReader(b)
	} else {
		leitor = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	rec := httptest.NewRecorder()
	c.handler.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

// pedirOK confere 200 e decodifica a resposta em T.
func pedirOK[T any](c cliente, metodo, caminho string, corpo any) T {
	c.t.Helper()
	status, b := c.pedir(metodo, caminho, corpo)
	if status != http.StatusOK {
		c.t.Fatalf("%s %s: status %d: %s", metodo, caminho, status, b)
	}
	var v T
	if err := json.Unmarshal(b, &v); err != nil {
		c.t.Fatalf("%s %s: JSON inválido: %v\n%s", metodo, caminho, err, b)
	}
	return v
}

// status confere o status esperado e devolve o corpo JSON como map.
func (c cliente) status(metodo, caminho string, corpo any, quer int) map[string]any {
	c.t.Helper()
	status, b := c.pedir(metodo, caminho, corpo)
	if status != quer {
		c.t.Fatalf("%s %s: status %d, queria %d: %s", metodo, caminho, status, quer, b)
	}
	var v map[string]any
	_ = json.Unmarshal(b, &v)
	return v
}

type listaDeCards struct {
	Cards []estudo.Card `json:"cards"`
}

func TestAPICompleta(t *testing.T) {
	banco, err := estudo.Abrir(filepath.Join(t.TempDir(), "teste.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { banco.Fechar() })
	c := cliente{t, Novo(banco, iaFalsa{}, nil)}

	// Relógio fixo ao meio-dia: o teste não depende da hora em que roda, e dá para "pular" dias.
	ano, mes, dia := time.Now().Date()
	relogio := time.Date(ano, mes, dia, 12, 0, 0, 0, time.Local)
	t.Cleanup(estudo.FixarRelogio(func() time.Time { return relogio }))
	pularDias := func(n int) { relogio = relogio.AddDate(0, 0, n) }

	// Banco vazio: listas vazias precisam ser [] e não null, senão o frontend quebra no .map.
	_, bruto := c.pedir("GET", "/api/estado", nil)
	for _, trecho := range []string{`"areas":[]`, `"topicos":[]`} {
		if !strings.Contains(string(bruto), trecho) {
			t.Errorf("estado vazio sem %s: %s", trecho, bruto)
		}
	}
	_, bruto = c.pedir("GET", "/api/sessao", nil)
	if !strings.Contains(string(bruto), `"cards":[]`) {
		t.Errorf("sessão vazia devia ter cards: []: %s", bruto)
	}

	// Aprender um assunto: cria área, tópico, aula e 5 cards.
	topico := pedirOK[estudo.Topico](c, "POST", "/api/aprender", map[string]string{"assunto": "subnetting ipv4"})
	if topico.Area != "Redes" || topico.Cards != 5 || topico.CardsNovos != 5 || topico.Status != "ativo" {
		t.Fatalf("tópico criado errado: %+v", topico)
	}
	sessao := pedirOK[listaDeCards](c, "GET", fmt.Sprintf("/api/sessao?topico_id=%d", topico.ID), nil).Cards
	if len(sessao) != 5 || len(sessao[0].Intervalos) != 4 || sessao[0].Intervalos["1"] != "em 1 min" || sessao[0].Etapa != "novo" {
		t.Fatalf("sessão do tópico: %d cards, intervalos %v", len(sessao), sessao[0].Intervalos)
	}
	if sessao[1].Tipo != "multipla" || len(sessao[1].Opcoes) != 4 || sessao[0].Opcoes == nil {
		t.Errorf("opções erradas: %+v / %+v", sessao[1].Opcoes, sessao[0].Opcoes)
	}

	// 4 acertos no nível 1, dentro de uma sessão de estudo: o quarto sobe o tópico para o 2.
	pratica := map[string]string{"id": "pratica-1", "tipo": "topico"}
	var res estudo.ResultadoAvaliacao
	for i, card := range sessao[:4] {
		res = pedirOK[estudo.ResultadoAvaliacao](c, "POST", fmt.Sprintf("/api/cards/%d/avaliar", card.ID),
			map[string]any{"nota": 3, "sessao": pratica, "tempo_ms": 4200})
		if (i == 3) != (res.Mudanca != nil) {
			t.Fatalf("avaliação %d: mudança %+v", i+1, res.Mudanca)
		}
	}
	if res.Mudanca.De != 1 || res.Mudanca.Para != 2 || res.Card.Novo {
		t.Errorf("depois de 4 acertos: %+v / %+v", res.Mudanca, res)
	}

	estado := pedirOK[estudo.Estado](c, "GET", "/api/estado", nil)
	if estado.Sequencia != 1 || estado.Topicos[0].Nivel != 2 || estado.Resumo.Novos != 1 {
		t.Errorf("estado depois de estudar: %+v", estado)
	}

	// Perguntas novas: o tópico já foi praticado hoje, então nada de pergunta nova hoje.
	if d := pedirOK[listaDeCards](c, "POST", "/api/sessao/desafios", map[string]any{}).Cards; len(d) != 0 {
		t.Fatalf("tópico praticado hoje não devia ganhar pergunta nova: %d", len(d))
	}
	pedirOK[estudo.ResultadoAvaliacao](c, "POST", fmt.Sprintf("/api/cards/%d/avaliar", sessao[4].ID), map[string]int{"nota": 3})
	if e := pedirOK[estudo.Estado](c, "GET", "/api/estado", nil); e.Resumo.PodeMais != 0 || e.Resumo.PerguntasNovas != 0 {
		t.Errorf("hoje não há perguntas novas a pedir: %+v", e.Resumo)
	}

	// Dias depois: uma pergunta nova (aberta, no nível 2) e só uma no dia, por mais sessões que abra.
	pularDias(10)
	if e := pedirOK[estudo.Estado](c, "GET", "/api/estado", nil); e.Resumo.PerguntasNovas != 1 {
		t.Errorf("devia prometer 1 pergunta nova: %+v", e.Resumo)
	}
	desafios := pedirOK[listaDeCards](c, "POST", "/api/sessao/desafios", map[string]any{}).Cards
	if len(desafios) != 1 || desafios[0].Tipo != "aberta" || desafios[0].Nivel != 2 || desafios[0].Origem != "desafio" {
		t.Fatalf("desafios: %+v", desafios)
	}
	if de2 := pedirOK[listaDeCards](c, "POST", "/api/sessao/desafios", map[string]any{}).Cards; len(de2) != 0 {
		t.Errorf("no mesmo dia não devia gerar de novo: %d", len(de2))
	}
	if mais := pedirOK[listaDeCards](c, "POST", "/api/sessao/desafios", map[string]int{"quantidade": 3}).Cards; len(mais) != 0 {
		t.Errorf("com pergunta nova esperando, não devia gerar outra: %d", len(mais))
	}

	correcao := pedirOK[ia.Correcao](c, "POST", fmt.Sprintf("/api/cards/%d/corrigir", desafios[0].ID), map[string]string{"resposta": "SELECT 1"})
	if correcao.Veredito != "Quase lá." || len(correcao.Pontos) != 1 {
		t.Errorf("correção: %+v", correcao)
	}
	res = pedirOK[estudo.ResultadoAvaliacao](c, "POST", fmt.Sprintf("/api/cards/%d/avaliar", desafios[0].ID), map[string]any{"nota": 1, "resposta": "x"})
	if res.Mudanca != nil {
		t.Fatalf("1 erro não devia mudar o nível: %+v", res)
	}
	// O card errado entra na fase de aprendizagem e volta nesta sessão.
	if res.VoltaEm != estudo.PassoErroNovo || res.Card.Etapa != "aprendendo" {
		t.Errorf("card errado: volta_em %d, etapa %q", res.VoltaEm, res.Card.Etapa)
	}
	if res.Sequencia < 1 {
		t.Errorf("respondeu hoje: a sequência devia contar hoje, veio %d", res.Sequencia)
	}
	if s := pedirOK[listaDeCards](c, "GET", "/api/sessao", nil).Cards; !slices.ContainsFunc(s, func(x estudo.Card) bool { return x.ID == desafios[0].ID }) {
		t.Errorf("o card errado devia continuar na sessão de hoje")
	}

	// No dia seguinte, a pessoa pede mais: vem uma por tópico (aqui, um tópico só).
	pularDias(1)
	if e := pedirOK[estudo.Estado](c, "GET", "/api/estado", nil); e.Resumo.PodeMais != 1 {
		t.Errorf("devia poder pedir 1 pergunta: %+v", e.Resumo)
	}
	mais := pedirOK[listaDeCards](c, "POST", "/api/sessao/desafios", map[string]int{"quantidade": 3}).Cards
	if len(mais) != 1 {
		t.Fatalf("pedi 3 perguntas num tópico só e vieram %d", len(mais))
	}
	c.status("POST", "/api/sessao/desafios", map[string]int{"quantidade": 11}, 422)

	// Chat em streaming, e um erro no meio dele separado por \x1e.
	status, corpo := c.pedir("POST", "/api/chat", map[string]any{
		"mensagens": []map[string]string{{"papel": "ia", "texto": "oi"}, {"papel": "eu", "texto": "o que é DNS?"}},
		"card_id":   sessao[0].ID})
	if status != 200 || string(corpo) != "Olá, isto é **markdown**." {
		t.Errorf("chat: %d %q", status, corpo)
	}
	_, corpo = c.pedir("POST", "/api/chat", map[string]any{"mensagens": []map[string]string{{"papel": "eu", "texto": "falhe"}}})
	if string(corpo) != "Parcial\x1ecaiu" {
		t.Errorf("erro no chat: %q", corpo)
	}
	c.status("POST", "/api/chat", map[string]any{"mensagens": []map[string]string{{"papel": "ia", "texto": "só a IA"}}}, 400)

	// A pergunta do chat vira 3 cards num tópico novo, para amanhã (fora da sessão de hoje).
	doChat := pedirOK[listaDeCards](c, "POST", "/api/chat/cards", map[string]any{"pergunta": "o que é DNS?", "resposta": "...", "card_id": sessao[0].ID}).Cards
	if len(doChat) != 3 || doChat[0].Topico != "DNS" || doChat[0].Origem != "chat" || !doChat[0].Novo {
		t.Fatalf("cards do chat: %+v", doChat)
	}
	pedirOK[map[string]bool](c, "POST", "/api/cards/excluir", map[string][]int64{"ids": {doChat[2].ID}})
	for _, card := range pedirOK[listaDeCards](c, "GET", "/api/sessao", nil).Cards {
		if card.Origem == "chat" {
			t.Errorf("card do chat entrou na sessão de hoje: %+v", card)
		}
	}

	// Trilha: sugerir, salvar na fila e sugerir de novo (agora "já existe").
	type trilha struct {
		Area  string         `json:"area"`
		Icone string         `json:"icone"`
		Itens []itemSugerido `json:"itens"`
	}
	tr := pedirOK[trilha](c, "POST", "/api/trilhas/sugerir", map[string]string{"objetivo": "linux"})
	if len(tr.Itens) != 2 || tr.Itens[0].JaExiste {
		t.Fatalf("trilha: %+v", tr)
	}
	if salvo := pedirOK[map[string]any](c, "POST", "/api/trilhas", tr); salvo["preparando"] != float64(2) {
		t.Errorf("a trilha devia mandar preparar 2 tópicos: %v", salvo)
	}
	// A IA prepara os tópicos em segundo plano: espera até nenhum estar "preparando".
	for prazo := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		preparando := 0
		for _, tp := range pedirOK[estudo.Estado](c, "GET", "/api/estado", nil).Topicos {
			if tp.Preparando {
				preparando++
			}
		}
		if preparando == 0 {
			break
		}
		if time.Now().After(prazo) {
			t.Fatalf("%d tópicos ainda preparando depois de 5 s", preparando)
		}
	}
	if tr = pedirOK[trilha](c, "POST", "/api/trilhas/sugerir", map[string]string{"objetivo": "linux"}); !tr.Itens[0].JaExiste {
		t.Errorf("depois de salvar, devia marcar ja_existe: %+v", tr)
	}

	estado = pedirOK[estudo.Estado](c, "GET", "/api/estado", nil)
	if estado.Amanha.Chat != 2 {
		t.Errorf("amanhã devia ter 2 cards do chat: %+v", estado.Amanha)
	}
	// Os tópicos da trilha já chegam prontos: ativos, com aula e 5 perguntas cada.
	var trilhaID int64
	for _, tp := range estado.Topicos {
		if tp.Status == "fila" {
			t.Errorf("tópico da trilha não foi preparado: %+v", tp)
		}
		if strings.HasPrefix(tp.Nome, "Permiss") {
			trilhaID = tp.ID
		}
	}
	comecou := pedirOK[estudo.Topico](c, "GET", fmt.Sprintf("/api/topicos/%d", trilhaID), nil)
	if comecou.Status != "ativo" || comecou.Area != "Linux" || comecou.Cards != 5 || comecou.Aula == "" {
		t.Errorf("tópico preparado da trilha: %+v", comecou)
	}
	// Clicar num tópico que já ficou pronto não pede outra aula (continua com 5 cards).
	if deNovo := pedirOK[estudo.Topico](c, "POST", fmt.Sprintf("/api/topicos/%d/comecar", trilhaID), nil); deNovo.Cards != 5 {
		t.Errorf("começar um tópico já pronto duplicou os cards: %+v", deNovo)
	}

	// Desempenho: 5 Bom no 1º dia + 1 Errei 10 dias depois = 6 revisões, 83% de acerto.
	d := pedirOK[estudo.Desempenho](c, "GET", "/api/desempenho?dias=30", nil)
	if d.Cards != 6 || d.Acerto == nil || *d.Acerto != 83 || d.DiasComEstudo != 2 || d.Sequencia != 1 {
		t.Errorf("desempenho: %+v", d)
	}
	if len(d.Semanas) != 8 || len(d.Previsao) != 7 || len(d.Calendario) < 99 || len(d.PorArea) != 1 {
		t.Errorf("listas do desempenho: semanas %d, previsão %d, calendário %d, áreas %d",
			len(d.Semanas), len(d.Previsao), len(d.Calendario), len(d.PorArea))
	}
	if d.Previsao[0].Rotulo != "Hoje" || d.Previsao[1].Rotulo != "Amanhã" || d.Previsao[1].Cards < 2 {
		t.Errorf("previsão: %+v", d.Previsao)
	}
	linux := pedirOK[estudo.Desempenho](c, "GET", fmt.Sprintf("/api/desempenho?dias=7&area_id=%d", comecou.AreaID), nil)
	if linux.Cards != 0 || len(linux.Topicos) != 2 { // os 2 tópicos da trilha, já preparados
		t.Errorf("filtro de área: %+v", linux)
	}

	// Erros: cada um com status certo e "detail" em texto, que é o que o frontend mostra.
	casos := []struct {
		metodo, caminho string
		corpo           any
		quer            int
	}{
		{"POST", "/api/aprender", map[string]string{"assunto": "x"}, 422},
		{"POST", "/api/aprender", map[string]string{"assunto": "falhe"}, 502},
		{"POST", "/api/aprender", "isto não é um objeto", 422},
		{"POST", "/api/cards/99999/avaliar", map[string]int{"nota": 3}, 404},
		{"POST", "/api/cards/1/avaliar", map[string]int{"nota": 7}, 422},
		{"POST", "/api/cards/abc/avaliar", map[string]int{"nota": 3}, 422},
		{"POST", fmt.Sprintf("/api/cards/%d/avaliar", sessao[0].ID), map[string]any{"nota": 3, "sessao": map[string]string{"id": "x", "tipo": "maratona"}}, 422},
		{"GET", "/api/topicos/99999", nil, 404},
		{"GET", "/api/desempenho?dias=3", nil, 422},
		{"GET", "/api/nao-existe", nil, 404},
	}
	for _, caso := range casos {
		v := c.status(caso.metodo, caso.caminho, caso.corpo, caso.quer)
		if detalhe, _ := v["detail"].(string); detalhe == "" {
			t.Errorf("%s %s sem detail em texto: %v", caso.metodo, caso.caminho, v)
		}
	}
	// Sem internet o 502 avisa "offline", para o frontend seguir a revisão sem a IA.
	// Nos outros erros da IA o campo nem aparece (omitempty).
	if v := c.status("POST", "/api/aprender", map[string]string{"assunto": "sem internet"}, 502); v["offline"] != true {
		t.Errorf("sem internet devia vir com offline: true, veio %v", v)
	}
	if v := c.status("POST", "/api/aprender", map[string]string{"assunto": "falhe"}, 502); v["offline"] != nil {
		t.Errorf("erro comum da IA não devia ter offline, veio %v", v)
	}

	// Método errado cai na rota coringa "/api/" e vira 404 em JSON (não 405).
	c.status("GET", "/api/aprender", nil, http.StatusNotFound)

	// Excluir o tópico apaga os cards dele junto (chave estrangeira com ON DELETE CASCADE).
	pedirOK[map[string]bool](c, "DELETE", fmt.Sprintf("/api/topicos/%d", topico.ID), nil)
	c.status("GET", fmt.Sprintf("/api/topicos/%d", topico.ID), nil, 404)
	c.status("POST", fmt.Sprintf("/api/cards/%d/avaliar", sessao[0].ID), map[string]int{"nota": 3}, 404)
}

func novoCliente(t *testing.T) cliente {
	banco, err := estudo.Abrir(filepath.Join(t.TempDir(), "teste.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { banco.Fechar() })
	return cliente{t, Novo(banco, iaFalsa{}, nil)}
}
