package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"meucaderno/backend/estudo"
)

func (s *Servidor) sessao(w http.ResponseWriter, r *http.Request) error {
	var topicoID int64
	if v := r.URL.Query().Get("topico_id"); v != "" {
		var err error
		if topicoID, err = strconv.ParseInt(v, 10, 64); err != nil {
			return invalido("topico_id inválido.")
		}
	}
	var cards []estudo.Card
	err := s.banco.Transacao(func(tx *sql.Tx) (err error) {
		cards, err = s.banco.MontarSessao(tx, topicoID)
		return err
	})
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"cards": naoNulo(cards)})
}

// gerarDesafios cria perguntas novas sobre tópicos já estudados, no nível atual de cada um.
func (s *Servidor) gerarDesafios(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		Quantidade int `json:"quantidade"` // 0 = não veio: usa o padrão
	}](w, r)
	if err != nil {
		return err
	}
	if p.Quantidade < 0 || p.Quantidade > estudo.MaxPerguntasExtras {
		return invalido("A quantidade precisa ser de 1 a %d.", estudo.MaxPerguntasExtras)
	}

	if !s.gerandoDesafios.TryLock() {
		return ok(w, map[string]any{"cards": []estudo.Card{}}) // outra geração já está rodando
	}
	defer s.gerandoDesafios.Unlock()

	var topicos []estudo.TopicoDesafio
	porTopico := estudo.DesafiosPorTopico
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		var err error
		if p.Quantidade > 0 {
			// Pedido da pessoa: uma pergunta por tópico, em até "quantidade" tópicos. Tópicos
			// que já apareceram hoje ficam de fora, então pode vir menos que o pedido.
			topicos, err = estudo.TopicosParaDesafio(tx, p.Quantidade, true)
			porTopico = 1
		} else {
			topicos, err = estudo.TopicosParaDesafio(tx, estudo.DesafiosTopicos, false)
		}
		if err != nil {
			return err
		}
		for i := range topicos {
			if topicos[i].Existentes, err = estudo.PerguntasDoTopico(tx, topicos[i].ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if len(topicos) == 0 {
		return ok(w, map[string]any{"cards": []estudo.Card{}})
	}

	// Um pedido à IA por tópico, em paralelo; cada um escreve só no seu índice.
	novos := make([][]estudo.CardNovo, len(topicos))
	erros := make([]error, len(topicos))
	var wg sync.WaitGroup
	for i, t := range topicos {
		wg.Go(func() {
			novos[i], erros[i] = s.ia.GerarDesafios(r.Context(), t.Nome, t.Area, t.Nivel, t.Existentes, porTopico)
		})
	}
	wg.Wait()

	var cards []estudo.Card
	var primeiroErro error
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		var ids []int64
		for i, t := range topicos {
			if erros[i] != nil {
				primeiroErro = primeiroNaoNil(primeiroErro, erros[i])
				continue
			}
			for _, c := range novos[i] {
				id, err := estudo.InserirCard(tx, t.ID, c, "desafio", zeroHora)
				if err != nil {
					return err
				}
				ids = append(ids, id)
			}
			if err := estudo.MarcarDesafio(tx, t.ID); err != nil {
				return err
			}
		}
		var err error
		cards, err = estudo.CardsPorIDs(tx, ids)
		return err
	})
	if err != nil {
		return err
	}
	if len(cards) == 0 && primeiroErro != nil {
		return primeiroErro // todos falharam: mostra o motivo do primeiro
	}
	if p.Quantidade > 0 && len(cards) > p.Quantidade {
		cards = cards[:p.Quantidade]
	}
	return ok(w, map[string]any{"cards": naoNulo(cards)})
}

func primeiroNaoNil(a, b error) error {
	if a != nil {
		return a
	}
	return b
}

func (s *Servidor) cardOuNil(tx *sql.Tx, id int64) (*estudo.Card, error) {
	if id == 0 {
		return nil, nil
	}
	card, err := estudo.ObterCard(tx, id)
	if errors.Is(err, estudo.ErrNaoEncontrado) {
		return nil, nil
	}
	return card, err
}

// conferir diz se a alternativa escolhida está certa e qual nota sugerir (estudo.Conferir).
// Com {"nao_sei": true}, é o "Não sei, mostrar a resposta" de uma pergunta escrita.
func (s *Servidor) conferir(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	p, err := lerCorpo[struct {
		Escolha *int `json:"escolha"` // ponteiro: a alternativa 0 é válida, então "não veio" é nil
		NaoSei  bool `json:"nao_sei"`
	}](w, r)
	if err != nil {
		return err
	}
	var card *estudo.Card
	if err := s.banco.Transacao(func(tx *sql.Tx) (err error) { card, err = s.cardOuNil(tx, id); return err }); err != nil {
		return err
	}
	if card == nil {
		return falha(http.StatusNotFound, "Card não encontrado.")
	}
	conf, err := estudo.Conferir(card, p.Escolha, p.NaoSei)
	if errors.Is(err, estudo.ErrInvalido) {
		return invalido("Escolha uma das alternativas deste card.")
	}
	if err != nil {
		return err
	}
	return ok(w, conf)
}

// teoriaDoCard devolve a aula do tópico do card, para consultar durante a revisão.
// Acima de estudo.NivelMaxTeoria a teoria fica fechada (403).
func (s *Servidor) teoriaDoCard(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	var topico *estudo.Topico
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		card, err := s.cardOuNil(tx, id)
		if err != nil {
			return err
		}
		if card == nil {
			return falha(http.StatusNotFound, "Card não encontrado.")
		}
		if !card.TeoriaLiberada {
			return falha(http.StatusForbidden, "%s", estudo.AvisoTeoriaFechada)
		}
		topico, err = estudo.ObterTopico(tx, card.TopicoID)
		return err
	})
	if err != nil {
		return err
	}
	return ok(w, topico)
}

func (s *Servidor) corrigir(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	p, err := lerCorpo[struct {
		Resposta string `json:"resposta"`
	}](w, r)
	if err != nil {
		return err
	}
	if err := tamanho("resposta", p.Resposta, 1, 8000); err != nil {
		return err
	}
	var card *estudo.Card
	if err := s.banco.Transacao(func(tx *sql.Tx) (err error) { card, err = s.cardOuNil(tx, id); return err }); err != nil {
		return err
	}
	if card == nil {
		return falha(http.StatusNotFound, "Card não encontrado.")
	}
	correcao, err := s.ia.Corrigir(r.Context(), card, p.Resposta)
	if err != nil {
		return err
	}
	return ok(w, correcao)
}

func (s *Servidor) avaliar(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	p, err := lerCorpo[struct {
		Nota     int            `json:"nota"`
		Resposta *string        `json:"resposta"` // ponteiro: distingue "não veio" (nil) de ""
		Sessao   *estudo.Sessao `json:"sessao"`
		TempoMs  int            `json:"tempo_ms"`
		Teoria   bool           `json:"teoria"`
	}](w, r)
	if err != nil {
		return err
	}
	if p.Nota < 1 || p.Nota > 4 {
		return invalido("A nota precisa ser de 1 a 4.")
	}
	var res *estudo.ResultadoAvaliacao
	err = s.banco.Transacao(func(tx *sql.Tx) (err error) {
		res, err = estudo.Avaliar(tx, id, estudo.Resposta{Nota: p.Nota, Texto: p.Resposta, Sessao: p.Sessao, TempoMs: p.TempoMs, Teoria: p.Teoria})
		return err
	})
	if errors.Is(err, estudo.ErrNaoEncontrado) {
		return falha(http.StatusNotFound, "Card não encontrado.")
	}
	if errors.Is(err, estudo.ErrInvalido) {
		return invalido(`A sessão precisa de um "id" e de um "tipo" ("dia", "topico", "escolhida" ou "extras").`)
	}
	if err != nil {
		return err
	}
	return ok(w, res)
}

// editarCard corrige a pergunta ou a resposta de um card (lista de cards do material).
func (s *Servidor) editarCard(w http.ResponseWriter, r *http.Request) error {
	id, err := lerID(r)
	if err != nil {
		return err
	}
	p, err := lerCorpo[struct {
		Pergunta string `json:"pergunta"`
		Resposta string `json:"resposta"`
	}](w, r)
	if err != nil {
		return err
	}
	if err := tamanho("pergunta", strings.TrimSpace(p.Pergunta), 1, 2000); err != nil {
		return err
	}
	if err := tamanho("resposta", strings.TrimSpace(p.Resposta), 1, 4000); err != nil {
		return err
	}
	var card *estudo.Card
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		if err := estudo.EditarCard(tx, id, p.Pergunta, p.Resposta); err != nil {
			return err
		}
		var err error
		card, err = estudo.ObterCard(tx, id)
		return err
	})
	if errors.Is(err, estudo.ErrNaoEncontrado) {
		return falha(http.StatusNotFound, "Card não encontrado.")
	}
	if err != nil {
		return err
	}
	return ok(w, card)
}

func (s *Servidor) excluirCards(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		IDs []int64 `json:"ids"`
	}](w, r)
	if err != nil {
		return err
	}
	if err := s.banco.Transacao(func(tx *sql.Tx) error { return estudo.ExcluirCards(tx, p.IDs) }); err != nil {
		return err
	}
	return ok(w, okTrue)
}
