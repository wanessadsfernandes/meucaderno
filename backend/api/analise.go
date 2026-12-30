package api

// Análise da preparação: encerrar tira a foto dos números, pede a síntese à IA e guarda as duas;
// as preparações encerradas ficam numa lista para reabrir a análise.

import (
	"database/sql"
	"errors"
	"net/http"

	"meucaderno/backend/estudo"
	"meucaderno/backend/ia"
)

// encerrarPreparacao devolve a análise. Se a IA falhar, a preparação continua ativa.
func (s *Servidor) encerrarPreparacao(w http.ResponseWriter, r *http.Request) error {
	var prepID int64
	var pedido ia.PedidoAnalise
	err := s.banco.Transacao(func(tx *sql.Tx) error {
		prep, err := ativa(tx)
		if err != nil {
			return err
		}
		prepID, pedido.DescricaoVaga = prep.ID, prep.DescricaoVaga
		pedido.Numeros, pedido.Simulados, err = estudo.FotoDaPreparacao(tx)
		return err
	})
	if err != nil {
		return erroDaPreparacao(err)
	}
	sintese, err := s.ia.AnalisePreparacao(r.Context(), pedido)
	if err != nil {
		return err
	}
	analise := pedido.Numeros
	analise.Sintese = *sintese
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		return estudo.EncerrarPreparacao(tx, prepID, analise)
	})
	if err != nil {
		return erroDaPreparacao(err)
	}
	return ok(w, analise)
}

func (s *Servidor) preparacoesAnteriores(w http.ResponseWriter, _ *http.Request) error {
	var lista []estudo.PreparacaoAnterior
	err := s.banco.Transacao(func(tx *sql.Tx) (err error) {
		lista, err = estudo.PreparacoesAnteriores(tx)
		return err
	})
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"anteriores": lista})
}

func (s *Servidor) verAnalise(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	var analise *estudo.AnalisePreparacao
	err = s.banco.Transacao(func(tx *sql.Tx) (err error) {
		analise, err = estudo.ObterAnalise(tx, id)
		return err
	})
	if errors.Is(err, estudo.ErrNaoEncontrado) {
		return falha(http.StatusNotFound, "Esta preparação não tem análise.")
	}
	if err != nil {
		return err
	}
	return ok(w, analise)
}
