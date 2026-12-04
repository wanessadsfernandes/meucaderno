package api

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"

	"meucaderno/backend/estudo"
)

func (s *Servidor) estado(w http.ResponseWriter, _ *http.Request) error {
	var e *estudo.Estado
	err := s.banco.Transacao(func(tx *sql.Tx) (err error) {
		e, err = s.banco.LerEstado(tx)
		return err
	})
	if err != nil {
		return err
	}
	for i := range e.Topicos {
		e.Topicos[i].Preparando = s.preparo.tem(e.Topicos[i].ID)
	}
	return ok(w, e)
}

func (s *Servidor) aprender(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		Assunto string `json:"assunto"`
	}](w, r)
	if err != nil {
		return err
	}
	assunto := strings.TrimSpace(p.Assunto)
	if err := tamanho("assunto", assunto, 2, 500); err != nil {
		return err
	}
	topico, err := s.aulaECards(r.Context(), assunto, 0)
	if err != nil {
		return err
	}
	return ok(w, topico)
}

func (s *Servidor) comecarTopico(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	if !s.preparo.marcar(id) {
		return falha(http.StatusConflict, "A IA ainda está preparando este tópico. Ele fica pronto em alguns segundos.")
	}
	defer s.preparo.desmarcar(id)
	topico, err := s.aulaECards(r.Context(), "", id)
	if err != nil {
		return err
	}
	return ok(w, topico)
}

// aulaECards pede a aula à IA e grava o tópico e os cards. Com topicoID != 0, é um tópico
// de trilha ainda sem aula. Também é usada pelo preparo em segundo plano (preparo.go).
//
// A chamada à IA fica fora da transação: pode levar dezenas de segundos e travaria o banco.
func (s *Servidor) aulaECards(ctx context.Context, assunto string, topicoID int64) (*estudo.Topico, error) {
	var areas []string
	var areaFixa string
	var pronto *estudo.Topico // o tópico já tinha aula: não chama a IA de novo
	err := s.banco.Transacao(func(tx *sql.Tx) error {
		var err error
		if areas, err = estudo.NomesAreas(tx); err != nil {
			return err
		}
		if topicoID == 0 {
			return nil
		}
		if t, err := estudo.ObterTopico(tx, topicoID); err == nil && t.Aula != "" {
			pronto = t
			return nil
		}
		nome, descricao, area, err := estudo.DadosParaAula(tx, topicoID)
		if errors.Is(err, estudo.ErrNaoEncontrado) {
			return falha(http.StatusNotFound, "Tópico não encontrado.")
		}
		assunto, areaFixa = nome, area
		if descricao != "" {
			assunto += " (" + descricao + ")"
		}
		return err
	})
	if err != nil || pronto != nil {
		return pronto, err
	}

	aula, err := s.ia.CriarAula(ctx, assunto, areas, areaFixa)
	if err != nil {
		return nil, err
	}

	var topico *estudo.Topico
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		var err error
		if topicoID != 0 {
			// outro pedido pode ter escrito a aula enquanto a IA respondia
			if t, err := estudo.ObterTopico(tx, topicoID); err == nil && t.Aula != "" {
				topico = t
				return nil
			}
			err = estudo.AtivarTopico(tx, topicoID)
		} else {
			var areaID int64
			if areaID, err = estudo.AreaPorNome(tx, aula.Area, aula.Icone); err == nil {
				topicoID, err = estudo.TopicoPorNome(tx, areaID, aula.Topico, assunto, "ativo")
			}
		}
		if err != nil {
			return err
		}
		if err := estudo.SalvarAula(tx, topicoID, aula.Aula); err != nil {
			return err
		}
		for _, c := range aula.Cards {
			if _, err := estudo.InserirCard(tx, topicoID, c, "aula", zeroHora); err != nil {
				return err
			}
		}
		topico, err = estudo.ObterTopico(tx, topicoID)
		return err
	})
	return topico, err
}

func (s *Servidor) verTopico(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	var t *estudo.Topico
	err = s.banco.Transacao(func(tx *sql.Tx) (err error) {
		t, err = estudo.ObterTopico(tx, id)
		return err
	})
	if errors.Is(err, estudo.ErrNaoEncontrado) {
		return falha(http.StatusNotFound, "Tópico não encontrado.")
	}
	if err != nil {
		return err
	}
	return ok(w, t)
}

func (s *Servidor) excluirTopico(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	if err := s.banco.Transacao(func(tx *sql.Tx) error { return estudo.ExcluirTopico(tx, id) }); err != nil {
		return err
	}
	return ok(w, okTrue)
}
