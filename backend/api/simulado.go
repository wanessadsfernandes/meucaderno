package api

// Simulado de entrevista: a IA faz o papel da entrevistadora, uma fala por pedido, e no fim
// avalia a entrevista e cada resposta. As respostas viram perguntas no assunto certo da preparação;
// as de apresentação e as comportamentais, no assunto comportamental.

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

// pedidoSimulado junta a vaga, os assuntos técnicos da preparação ativa e as perguntas dos outros
// simulados dela às falas do simulado simuladoID (0: um que ainda vai ser criado). O assunto
// comportamental fica de fora: as perguntas dele vêm do roteiro (estudo.TipoDaPergunta).
func pedidoSimulado(tx *sql.Tx, simuladoID int64, falas []estudo.Fala, total int) (ia.PedidoSimulado, int64, error) {
	prep, err := ativa(tx)
	if err != nil {
		return ia.PedidoSimulado{}, 0, err
	}
	assuntos, err := resumoDosAssuntos(tx, prep.ID)
	if err != nil {
		return ia.PedidoSimulado{}, 0, err
	}
	assuntos = slices.DeleteFunc(assuntos, func(t estudo.TopicoResumido) bool { return t.Nome == estudo.NomeComportamental })
	jaFeitas, err := estudo.PerguntasJaFeitas(tx, prep.ID, simuladoID)
	return ia.PedidoSimulado{Vaga: prep.Vaga, Empresa: prep.Empresa, DescricaoVaga: prep.DescricaoVaga, Assuntos: assuntos,
		Falas: falas, Total: total, JaFeitas: jaFeitas}, prep.ID, err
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
		if pedido, prepID, err = pedidoSimulado(tx, 0, nil, p.Total); err != nil {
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
		pedido, _, err = pedidoSimulado(tx, id, nil, sim.Total)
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
	var prepID int64
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		if sim, err = estudo.ObterSimulado(tx, id); err != nil {
			return err
		}
		falas := sim.Falas
		if sim.Esperando() && !sim.Terminou {
			falas = falas[:len(falas)-1]
		}
		pedido, prepID, err = pedidoSimulado(tx, id, falas, sim.Total)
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

	feedback, err := s.ia.FeedbackSimulado(r.Context(), pedido)
	if err != nil {
		return err
	}
	nomes := map[int64]string{}
	for _, a := range pedido.Assuntos {
		nomes[a.ID] = a.Nome
	}
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		var comportamental int64 // criado na primeira resposta que não é técnica
		retornos := make([]estudo.RetornoResposta, 0, len(feedback.Itens))
		for _, it := range feedback.Itens {
			if estudo.TipoDaPergunta(it.Pergunta) != estudo.PerguntaTecnica {
				if comportamental == 0 {
					if comportamental, err = estudo.AssuntoComportamental(tx, prepID); err != nil {
						return err
					}
					nomes[comportamental] = estudo.NomeComportamental
				}
				it.TopicoID = comportamental
			}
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
		if _, err := estudo.EncerrarSimulado(tx, sim, feedback.Geral, retornos); err != nil {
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
