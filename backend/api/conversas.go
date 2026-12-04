package api

import (
	"database/sql"
	"errors"
	"net/http"

	"meucaderno/backend/estudo"
)

func (s *Servidor) listarConversas(w http.ResponseWriter, r *http.Request) error {
	var lista []estudo.ConversaResumo
	err := s.banco.Transacao(func(tx *sql.Tx) (err error) {
		lista, err = estudo.ListarConversas(tx, r.URL.Query().Get("busca"), 200)
		return err
	})
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"conversas": lista})
}

// conversaAtual devolve a conversa de hoje para o chat continuar nela ({"conversa": null} se não há).
func (s *Servidor) conversaAtual(w http.ResponseWriter, _ *http.Request) error {
	var c *estudo.Conversa
	err := s.banco.Transacao(func(tx *sql.Tx) (err error) {
		c, err = estudo.ConversaDeHoje(tx)
		return err
	})
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"conversa": c})
}

func (s *Servidor) verConversa(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	var c *estudo.Conversa
	err = s.banco.Transacao(func(tx *sql.Tx) (err error) {
		c, err = estudo.ObterConversa(tx, id)
		return err
	})
	if errors.Is(err, estudo.ErrNaoEncontrado) {
		return falha(http.StatusNotFound, "Conversa não encontrada.")
	}
	if err != nil {
		return err
	}
	return ok(w, c)
}

func (s *Servidor) excluirConversa(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	err = s.banco.Transacao(func(tx *sql.Tx) error { return estudo.ExcluirConversa(tx, id) })
	if errors.Is(err, estudo.ErrNaoEncontrado) {
		return falha(http.StatusNotFound, "Conversa não encontrada.")
	}
	if err != nil {
		return err
	}
	return ok(w, okTrue)
}
