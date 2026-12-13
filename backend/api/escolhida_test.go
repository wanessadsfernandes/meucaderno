package api

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"meucaderno/backend/estudo"
)

// TestRevisaoEscolhidaPelaAPI: a prévia bate com os cards servidos, as respostas contam como na
// revisão do dia e pedidos inválidos voltam 422 com "detail".
func TestRevisaoEscolhidaPelaAPI(t *testing.T) {
	relogio := time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local)
	t.Cleanup(estudo.FixarRelogio(func() time.Time { return relogio }))
	c := novoCliente(t)

	topico := pedirOK[estudo.Topico](c, "POST", "/api/aprender", map[string]string{"assunto": "Present perfect"})
	pedido := map[string]any{"topicos": []int64{topico.ID}, "quais": "todos"}
	if e := pedirOK[estudo.Estado](c, "GET", "/api/estado", nil); e.Topicos[0].Escolhivel {
		t.Errorf("tópico só com cards novos não devia dar para marcar: %+v", e.Topicos[0])
	}
	c.status("POST", "/api/sessao/escolhida/previa", pedido, http.StatusUnprocessableEntity)

	// Estuda os 5 cards: erra o primeiro (volta ainda hoje) e acha os outros fáceis (vão para dias).
	for i, card := range pedirOK[listaDeCards](c, "GET", "/api/sessao", nil).Cards {
		nota := 4
		if i == 0 {
			nota = 1
		}
		pedirOK[estudo.ResultadoAvaliacao](c, "POST", fmt.Sprintf("/api/cards/%d/avaliar", card.ID), map[string]int{"nota": nota})
	}
	relogio = relogio.AddDate(0, 0, 1)
	for quais, quer := range map[string]int{"todos": 5, "erro": 1, "hoje": 1} {
		pedido["quais"] = quais
		previa := pedirOK[estudo.Previa](c, "POST", "/api/sessao/escolhida/previa", pedido)
		cards := pedirOK[listaDeCards](c, "POST", "/api/sessao/escolhida", pedido).Cards
		if previa.Total != quer || len(cards) != quer || previa.Minutos != estudo.MinutosEstimados(quer) {
			t.Errorf("%s: prévia %+v e %d cards, queria %d", quais, previa, len(cards), quer)
		}
	}
	if e := pedirOK[estudo.Estado](c, "GET", "/api/estado", nil); !e.Topicos[0].Escolhivel {
		t.Errorf("tópico com cards estudados devia dar para marcar: %+v", e.Topicos[0])
	}

	// Responder um card da revisão escolhida conta como sempre (aqui, o dia seguido de hoje).
	pedido["quais"] = "todos"
	card := pedirOK[listaDeCards](c, "POST", "/api/sessao/escolhida", pedido).Cards[0]
	if res := pedirOK[estudo.ResultadoAvaliacao](c, "POST", fmt.Sprintf("/api/cards/%d/avaliar", card.ID), map[string]int{"nota": 3}); res.Sequencia != 2 {
		t.Errorf("a resposta devia contar para os dias seguidos: %d", res.Sequencia)
	}

	for _, rota := range []string{"/api/sessao/escolhida", "/api/sessao/escolhida/previa"} {
		for _, corpo := range []any{
			map[string]any{"topicos": []int64{}, "quais": "todos"},
			map[string]any{"topicos": []int64{99999}, "quais": "todos"},
			map[string]any{"topicos": []int64{topico.ID, 99999}, "quais": "erro"},
			map[string]any{"topicos": []int64{topico.ID}, "quais": "amanha"},
			"isto não é um objeto",
		} {
			v := c.status("POST", rota, corpo, http.StatusUnprocessableEntity)
			if detalhe, _ := v["detail"].(string); detalhe == "" {
				t.Errorf("%s %v sem detail: %v", rota, corpo, v)
			}
		}
	}
}
