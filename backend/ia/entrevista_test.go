package ia

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"meucaderno/backend/estudo"
)

func TestFalaSegueORoteiro(t *testing.T) {
	c, pedido, _ := servidorFalso(t, respostaJSON(`{"aprofundar":false,"texto":" Faz sentido. Me conta de um conflito na equipe. "}`, "end_turn"))
	p := PedidoSimulado{Vaga: "Estágio em IA", Empresa: "MJV", Total: 8, JaFeitas: []string{"Como funciona um RAG?"}, Falas: []estudo.Fala{
		{Papel: "entrevistadora", Texto: "Me conta de você.", Pergunta: 1},
		{Papel: "eu", Texto: "Sou a Wanessa.", Pergunta: 1},
		{Papel: "entrevistadora", Texto: "Como valida o JSON?", Pergunta: 2},
		{Papel: "eu", Texto: "Com schema.", Pergunta: 2},
	}}
	fala, err := c.FalaEntrevistadora(context.Background(), p, false, false)
	if err != nil {
		t.Fatal(err)
	}
	if fala.Texto != "Faz sentido. Me conta de um conflito na equipe." {
		t.Errorf("fala: %q", fala.Texto)
	}
	// A 3ª pergunta do roteiro é comportamental, a conversa diz o tipo de cada pergunta e as
	// perguntas dos simulados anteriores vão junto, para não repetir.
	enviado, _ := json.Marshal(*pedido)
	for _, esperado := range []string{"recruiting team of MJV", "question 3, a behavioural question", "(question 1, self-introduction)",
		"(question 2, technical)", "previous mock interviews", "- Como funciona um RAG?"} {
		if !strings.Contains(string(enviado), esperado) {
			t.Errorf("prompt sem %q", esperado)
		}
	}
}

func TestFeedbackComAvaliacaoGeral(t *testing.T) {
	resposta := `{"geral":{"fortes":[" Usou o projeto ","  ","Clareza","Calma","Ritmo"],"melhorar":["Feche com o resultado"]},
		"itens":[{"pergunta":1,"enunciado":"Fale de você","veredito":"Boa","classe":"medio","resumo":"r","faltou":"f","topico_id":-1,"nivel":9,
		"cards":[{"tipo":"flash","pergunta":"Fale de você","contexto":"","resposta":"Sou [seu nome]...","opcoes":[],"correta":-1,"explicacao":"","nivel":2}]}]}`
	c, _, _ := servidorFalso(t, respostaJSON(resposta, "end_turn"))
	r, err := c.FeedbackSimulado(context.Background(), PedidoSimulado{Vaga: "Estágio em IA"})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(r.Geral.Fortes, []string{"Usou o projeto", "Clareza", "Calma"}) || len(r.Geral.Melhorar) != 1 {
		t.Errorf("avaliação geral: %+v", r.Geral)
	}
	if len(r.Itens) != 1 || r.Itens[0].Nivel != 5 || len(r.Itens[0].Cards) != 1 {
		t.Errorf("itens: %+v", r.Itens)
	}
}
