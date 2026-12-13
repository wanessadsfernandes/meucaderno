package estudo

import (
	"database/sql"
	"slices"
)

// escolhivel: o tópico pode entrar na revisão escolhida (ativo e com algum card já estudado). "t" é a tabela topicos.
const escolhivel = "t.status = 'ativo' AND EXISTS (SELECT 1 FROM cards c WHERE c.topico_id = t.id AND c.novo = 0)"

// errosPorCard conta, por card, os dias com alguma resposta abaixo de Bom (nota < 3, a mesma
// régua de acerto do nível) e guarda o erro mais recente.
const errosPorCard = `
JOIN (SELECT card_id, COUNT(DISTINCT dia) AS dias, MAX(revisado_em) AS ultimo
      FROM revisoes WHERE nota < 3 AND card_id IS NOT NULL GROUP BY card_id) e ON e.card_id = c.id`

// CardsEscolhidos monta a revisão escolhida pela lateral, com até MaxCardsEscolhidos cards já
// estudados dos tópicos marcados. Cards novos ficam de fora, então o limite diário não muda.
// quais (já validado pela API):
//   - "hoje": os que vencem até o fim de hoje (como na revisão do dia), por vencimento;
//   - "erro": os que você já errou, mais dias com erro primeiro e, no empate, o erro mais recente;
//   - "todos": todos, embaralhados.
//
// Devolve ErrInvalido se algum tópico não existe ou não pode ser escolhido.
func CardsEscolhidos(tx *sql.Tx, topicos []int64, quais string) ([]Card, error) {
	topicos = slices.Compact(slices.Sorted(slices.Values(topicos)))
	marcas, args := marcadores(topicos)
	var validos int
	err := tx.QueryRow("SELECT COUNT(*) FROM topicos t WHERE t.id IN ("+marcas+") AND "+escolhivel, args...).Scan(&validos)
	if err != nil {
		return nil, err
	}
	if validos != len(topicos) {
		return nil, ErrInvalido
	}

	filtro := " WHERE c.novo = 0 AND c.topico_id IN (" + marcas + ")"
	switch quais {
	case "hoje":
		args = append(args, instante(fimDoDia(agora())), MaxCardsEscolhidos)
		return consultarCards(tx, selectCard+filtro+" AND c.due < ? ORDER BY c.due LIMIT ?", args...)
	case "erro":
		args = append(args, MaxCardsEscolhidos)
		return consultarCards(tx, selectCard+errosPorCard+filtro+" ORDER BY e.dias DESC, e.ultimo DESC, c.id LIMIT ?", args...)
	default:
		args = append(args, MaxCardsEscolhidos)
		return consultarCards(tx, selectCard+filtro+" ORDER BY RANDOM() LIMIT ?", args...)
	}
}

// Previa é o que a bandeja da lateral mostra antes de começar.
type Previa struct {
	Total   int `json:"total"`
	Minutos int `json:"minutos"`
}

// PreviaEscolhida conta os cards que CardsEscolhidos serviria agora e estima o tempo.
func PreviaEscolhida(tx *sql.Tx, topicos []int64, quais string) (*Previa, error) {
	cards, err := CardsEscolhidos(tx, topicos, quais)
	if err != nil {
		return nil, err
	}
	return &Previa{Total: len(cards), Minutos: MinutosEstimados(len(cards))}, nil
}
