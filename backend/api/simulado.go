package api

// Simulado de entrevista: a IA faz o papel da entrevistadora, uma fala por pedido, e no fim
// avalia cada resposta. As lacunas viram perguntas no assunto certo da preparação.

import (
	"database/sql"
	"errors"
	"net/http"
	"slices"
	"strings"

	"meucaderno/backend/estudo"
	"meucaderno/backend/ia"
)

const maxRespostaSimulado = 8000

// pedidoSimulado junta a vaga e os assuntos da preparação ativa às falas do simulado.
func pedidoSimulado(tx *sql.Tx, falas []estudo.Fala, total int) (ia.PedidoSimulado, int64, error) {
	prep, err := ativa(tx)
	if err != nil {
		return ia.PedidoSimulado{}, 0, err
	}
	assuntos, err := resumoDosAssuntos(tx, prep.ID)
	return ia.PedidoSimulado{Vaga: prep.Vaga, DescricaoVaga: prep.DescricaoVaga, Assuntos: assuntos, Falas: falas, Total: total},
		prep.ID, err
}

// erroDoSimulado traduz os erros de regra do simulado para a tela.
func erroDoSimulado(err error) error {
	switch {
	case errors.Is(err, estudo.ErrNaoEncontrado):
		return falha(http.StatusNotFound, "Simulado não encontrado.")
	case errors.Is(err, estudo.ErrInvalido):
		return falha(http.StatusConflict, "Este simulado já mudou em outra aba. Atualize a página.")
	}
	return err
}

// comecarSimulado devolve o simulado aberto, se houver; senão, cria um com a primeira pergunta.
func (s *Servidor) comecarSimulado(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		Total int `json:"total"`
	}](w, r)
	if err != nil {
		return err
	}
	if !slices.Contains(estudo.TotaisSimulado, p.Total) {
		return invalido("Escolha 5, 8 ou 12 perguntas.")
	}
	var pedido ia.PedidoSimulado
	var prepID int64
	var aberto *estudo.Simulado
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		if pedido, prepID, err = pedidoSimulado(tx, nil, p.Total); err != nil {
			return err
		}
		_, aberto, err = estudo.SimuladosDaPreparacao(tx, prepID)
		return err
	})
	if err != nil {
		return erroDaPreparacao(err)
	}
	if aberto != nil {
		return ok(w, aberto)
	}
	fala, err := s.ia.FalaEntrevistadora(r.Context(), pedido, false, false)
	if err != nil {
		return err
	}
	var sim *estudo.Simulado
	err = s.banco.Transacao(func(tx *sql.Tx) (err error) {
		sim, err = estudo.CriarSimulado(tx, prepID, p.Total, fala.Texto)
		return err
	})
	if err != nil {
		return err
	}
	return ok(w, sim)
}

func (s *Servidor) verSimulado(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	var sim *estudo.Simulado
	err = s.banco.Transacao(func(tx *sql.Tx) (err error) {
		sim, err = estudo.ObterSimulado(tx, id)
		return err
	})
	if err != nil {
		return erroDoSimulado(err)
	}
	return ok(w, sim)
}

// responderSimulado grava a resposta e devolve o simulado com a próxima fala da entrevistadora.
func (s *Servidor) responderSimulado(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	p, err := lerCorpo[struct {
		Texto  string `json:"texto"`
		NaoSei bool   `json:"nao_sei"`
		Falada bool   `json:"falada"`
	}](w, r)
	if err != nil {
		return err
	}
	p.Texto = strings.TrimSpace(p.Texto)
	if !p.NaoSei {
		if err := tamanho("resposta", p.Texto, 1, maxRespostaSimulado); err != nil {
			return err
		}
	}

	var sim *estudo.Simulado
	var pedido ia.PedidoSimulado
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		if sim, err = estudo.ObterSimulado(tx, id); err != nil {
			return err
		}
		if sim.Encerrado || sim.Terminou || !sim.Esperando() {
			return estudo.ErrInvalido
		}
		pedido, _, err = pedidoSimulado(tx, nil, sim.Total)
		return err
	})
	if err != nil {
		return erroDoSimulado(err)
	}

	atual := sim.PerguntaAtual()
	resposta := estudo.Fala{Papel: "eu", Texto: p.Texto, Pergunta: atual, NaoSei: p.NaoSei, Falada: p.Falada && !p.NaoSei}
	if p.NaoSei {
		resposta.Texto = ""
	}
	pedido.Falas = append(sim.Falas, resposta)
	podeAprofundar := !p.NaoSei && !sim.Aprofundou()
	ultima := atual >= sim.Total
	fala, err := s.ia.FalaEntrevistadora(r.Context(), pedido, podeAprofundar, ultima)
	if err != nil {
		return err
	}
	proxima := estudo.Fala{Papel: "entrevistadora", Texto: fala.Texto, Pergunta: atual + 1}
	switch {
	case fala.Aprofundar:
		proxima.Pergunta, proxima.Aprofundamento = atual, true
	case ultima:
		proxima.Pergunta, proxima.Fim = atual, true
	}
	falas := append(pedido.Falas, proxima)
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		if err := estudo.SalvarFalas(tx, id, len(sim.Falas), falas); err != nil {
			return err
		}
		sim, err = estudo.ObterSimulado(tx, id)
		return err
	})
	if err != nil {
		return erroDoSimulado(err)
	}
	return ok(w, sim)
}

// encerrarSimulado pede o feedback das perguntas respondidas e grava a avaliação e os cards delas.
// Pode ser chamado no meio: a pergunta ainda sem resposta fica de fora.
func (s *Servidor) encerrarSimulado(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	var sim *estudo.Simulado
	var pedido ia.PedidoSimulado
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		if sim, err = estudo.ObterSimulado(tx, id); err != nil {
			return err
		}
		falas := sim.Falas
		if sim.Esperando() && !sim.Terminou {
			falas = falas[:len(falas)-1]
		}
		pedido, _, err = pedidoSimulado(tx, falas, sim.Total)
		return err
	})
	if err != nil {
		return erroDoSimulado(err)
	}
	if sim.Encerrado {
		return ok(w, sim)
	}
	if !sim.Respondeu() {
		return invalido("Responda pelo menos uma pergunta antes de ver o feedback.")
	}

	itens, err := s.ia.FeedbackSimulado(r.Context(), pedido)
	if err != nil {
		return err
	}
	nomes := map[int64]string{}
	for _, a := range pedido.Assuntos {
		nomes[a.ID] = a.Nome
	}
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		retornos := make([]estudo.RetornoResposta, 0, len(itens))
		for _, it := range itens {
			ret := estudo.RetornoResposta{Pergunta: it.Pergunta, Enunciado: it.Enunciado, Veredito: it.Veredito,
				Classe: it.Classe, Resumo: it.Resumo, Faltou: it.Faltou, Nivel: it.Nivel}
			// Só pergunta de um assunto da preparação ganha cards e entra na avaliação.
			if nome, ok := nomes[it.TopicoID]; ok {
				if _, err := estudo.InserirPerguntas(tx, it.TopicoID, it.Cards); err != nil {
					return err
				}
				ret.TopicoID, ret.Topico, ret.Cards = it.TopicoID, nome, len(it.Cards)
			}
			retornos = append(retornos, ret)
		}
		if _, err := estudo.EncerrarSimulado(tx, sim, retornos); err != nil {
			return err
		}
		sim, err = estudo.ObterSimulado(tx, id)
		return err
	})
	if err != nil {
		return erroDoSimulado(err)
	}
	return ok(w, sim)
}

func (s *Servidor) descartarSimulado(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	if err := s.banco.Transacao(func(tx *sql.Tx) error { return estudo.DescartarSimulado(tx, id) }); err != nil {
		return erroDoSimulado(err)
	}
	return ok(w, okTrue)
}
