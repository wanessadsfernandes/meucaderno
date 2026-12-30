package ia

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"meucaderno/backend/estudo"
)

func TestAnalisePreparacao(t *testing.T) {
	resposta := `{"resumo":" Quase pronta. ","fortes":["Projeto próprio"," "],"melhorar":["Fechar com o resultado"],
		"seguir":[{"assunto":" Agentes ","o_que":" Treinar casos "},{"assunto":"","o_que":"sem assunto"},{"assunto":"RAG","o_que":"Revisar"}]}`
	c, pedido, _ := servidorFalso(t, respostaJSON(resposta, "end_turn"))
	setenta := 70
	p := PedidoAnalise{
		Numeros: &estudo.AnalisePreparacao{Vaga: "Estágio em IA", Empresa: "MJV", Dias: 12, Prontidao: 35, Assuntos: []estudo.AssuntoAnalise{
			{Nome: "RAG", Area: "IA", Perguntas: 10, Acerto: &setenta}, {Nome: "Agentes", Area: "IA", Perguntas: 8}}},
		Simulados: []estudo.FeedbackSimulado{{Boas: 1, Geral: estudo.AvaliacaoGeral{Melhorar: []string{"Dar exemplos"}},
			Itens: []estudo.RetornoResposta{{Pergunta: 2, Enunciado: "O que é RAG?", Classe: "medio", Veredito: "Boa", Topico: "RAG", Faltou: "citar embeddings"}}}},
	}
	s, err := c.AnalisePreparacao(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	if s.Resumo != "Quase pronta." || len(s.Fortes) != 1 || len(s.Seguir) != 2 || s.Seguir[0] != (estudo.PassoSeguir{Assunto: "Agentes", OQue: "Treinar casos"}) {
		t.Errorf("síntese: %+v", s)
	}
	enviado, _ := json.Marshal(*pedido)
	for _, esperado := range []string{"at MJV", "Readiness at the end: 35% (average accuracy over the last 10 answers", "- RAG (area IA, 10 questions): 70%", "- Agentes (area IA, 8 questions): not trained",
		"Mock interview 1: 1 of 1", "To improve: Dar exemplos", `Q2 (technical, RAG) \"O que é RAG?\": medio, Boa. Missing: citar embeddings`} {
		if !strings.Contains(string(enviado), esperado) {
			t.Errorf("prompt sem %q", esperado)
		}
	}
}
