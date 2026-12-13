package api

import (
	"database/sql"
	"errors"
	"net/http"

	"meucaderno/backend/estudo"
)

// maxTopicosEscolhidos limita os ids de um pedido (cada um vira um parâmetro do SQLite).
const maxTopicosEscolhidos = 500

// sessaoEscolhida devolve os cards da revisão escolhida pela lateral (estudo.CardsEscolhidos).
func (s *Servidor) sessaoEscolhida(w http.ResponseWriter, r *http.Request) error {
	return s.escolhida(w, r, func(tx *sql.Tx, topicos []int64, quais string) (any, error) {
		cards, err := estudo.CardsEscolhidos(tx, topicos, quais)
		return map[string]any{"cards": naoNulo(cards)}, err
	})
}

// previaEscolhida diz quantos cards a revisão escolhida traria agora e quanto tempo leva.
func (s *Servidor) previaEscolhida(w http.ResponseWriter, r *http.Request) error {
	return s.escolhida(w, r, func(tx *sql.Tx, topicos []int64, quais string) (any, error) {
		return estudo.PreviaEscolhida(tx, topicos, quais)
	})
}

// escolhida lê {"topicos": [ids], "quais": "hoje" | "erro" | "todos"} e responde o que fn devolver.
func (s *Servidor) escolhida(w http.ResponseWriter, r *http.Request, fn func(tx *sql.Tx, topicos []int64, quais string) (any, error)) error {
	p, err := lerCorpo[struct {
		Topicos []int64 `json:"topicos"`
		Quais   string  `json:"quais"`
	}](w, r)
	if err != nil {
		return err
	}
	if len(p.Topicos) == 0 || len(p.Topicos) > maxTopicosEscolhidos {
		return invalido("Marque de 1 a %d tópicos.", maxTopicosEscolhidos)
	}
	if p.Quais != "hoje" && p.Quais != "erro" && p.Quais != "todos" {
		return invalido(`"quais" precisa ser "hoje", "erro" ou "todos".`)
	}
	var res any
	err = s.banco.Transacao(func(tx *sql.Tx) (err error) {
		res, err = fn(tx, p.Topicos, p.Quais)
		return err
	})
	if errors.Is(err, estudo.ErrInvalido) {
		return invalido("Algum tópico marcado não existe ou ainda não tem cards estudados.")
	}
	if err != nil {
		return err
	}
	return ok(w, res)
}
