package api

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"meucaderno/backend/estudo"
	"meucaderno/backend/ia"
)

// erroChat separa o texto normal de uma mensagem de erro no meio do streaming (o caractere
// "record separator", que nunca aparece num texto comum). O frontend divide a resposta nele.
const erroChat = "\x1e"

type mensagemPedido struct {
	Papel string `json:"papel"` // "eu" ou "ia"
	Texto string `json:"texto"`
}

// chat responde em streaming e guarda a conversa no histórico.
//
// O frontend manda a conversa inteira (contexto para a IA) e o id da conversa salva (0 = nova);
// só a última pergunta e a resposta nova são gravadas. Os ids voltam nos cabeçalhos
// X-Conversa-Id e X-Mensagem-Id, porque o corpo é o texto da IA chegando aos poucos.
func (s *Servidor) chat(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		Mensagens  []mensagemPedido `json:"mensagens"`
		CardID     int64            `json:"card_id"`     // null no JSON vira 0
		ConversaID int64            `json:"conversa_id"` // 0 = conversa nova
	}](w, r)
	if err != nil {
		return err
	}
	if n := len(p.Mensagens); n == 0 || p.Mensagens[n-1].Papel != "eu" || strings.TrimSpace(p.Mensagens[n-1].Texto) == "" {
		return falha(http.StatusBadRequest, "A última mensagem tem que ser uma pergunta.")
	}
	pergunta := p.Mensagens[len(p.Mensagens)-1].Texto

	// Só as últimas 20 falas, sem as vazias, começando por uma fala da pessoa (a API exige).
	recentes := p.Mensagens[max(0, len(p.Mensagens)-20):]
	var mensagens []ia.MensagemChat
	for _, m := range recentes {
		if strings.TrimSpace(m.Texto) == "" {
			continue
		}
		if len(mensagens) == 0 && m.Papel != "eu" {
			continue
		}
		mensagens = append(mensagens, ia.MensagemChat{Papel: m.Papel, Texto: m.Texto})
	}
	if len(mensagens) == 0 {
		return falha(http.StatusBadRequest, "Mensagem vazia.")
	}

	// Grava a pergunta (criando a conversa, se for a primeira) e já reserva a linha da resposta.
	var card *estudo.Card
	conversaID, respostaID := p.ConversaID, int64(0)
	err = s.banco.Transacao(func(tx *sql.Tx) (err error) {
		if card, err = s.cardOuNil(tx, p.CardID); err != nil {
			return err
		}
		if conversaID == 0 {
			var topicoID int64
			if card != nil {
				topicoID = card.TopicoID
			}
			if conversaID, err = estudo.CriarConversa(tx, pergunta, topicoID); err != nil {
				return err
			}
		}
		if _, err = estudo.SalvarMensagem(tx, conversaID, "eu", pergunta); err != nil {
			return err
		}
		respostaID, err = estudo.SalvarMensagem(tx, conversaID, "ia", "")
		return err
	})
	if errors.Is(err, estudo.ErrNaoEncontrado) {
		return falha(http.StatusNotFound, "Essa conversa não existe mais. Comece uma nova.")
	}
	if err != nil {
		return err
	}

	// A partir daqui a resposta já começou (status 200): erros vão no próprio texto.
	// O Flush a cada pedaço faz o texto aparecer enquanto a IA escreve.
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff") // navegadores não seguram o texto tentando adivinhar o tipo
	w.Header().Set("X-Conversa-Id", strconv.FormatInt(conversaID, 10))
	w.Header().Set("X-Mensagem-Id", strconv.FormatInt(respostaID, 10))
	envio := http.NewResponseController(w)
	var resposta strings.Builder // junta os pedaços para gravar a resposta inteira no fim
	escrever := func(pedaco string) {
		resposta.WriteString(pedaco)
		_, _ = w.Write([]byte(pedaco))
		_ = envio.Flush()
	}
	err = s.ia.ResponderChat(r.Context(), mensagens, card, escrever)
	if err != nil && !errors.Is(err, context.Canceled) {
		// A mensagem de erro vai para a tela, mas não para o histórico (não usa "escrever").
		_, _ = w.Write([]byte(erroChat + err.Error()))
		_ = envio.Flush()
	}

	// Guarda o que a IA escreveu (mesmo se parou no meio). Se não escreveu nada, apaga a linha
	// reservada: a pergunta fica no histórico sem resposta, como aconteceu na tela.
	texto := resposta.String()
	errGravar := s.banco.Transacao(func(tx *sql.Tx) error {
		if strings.TrimSpace(texto) == "" {
			return estudo.ExcluirMensagem(tx, respostaID)
		}
		return estudo.AtualizarMensagem(tx, respostaID, texto)
	})
	if errGravar != nil {
		log.Printf("chat: não deu para gravar a resposta %d: %v", respostaID, errGravar)
	}
	return nil
}

// cardsDoChat transforma uma pergunta do chat em 3 cards (a pergunta + 2 relacionadas) para amanhã.
func (s *Servidor) cardsDoChat(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		Pergunta   string `json:"pergunta"`
		Resposta   string `json:"resposta"`
		CardID     int64  `json:"card_id"`
		MensagemID int64  `json:"mensagem_id"` // a resposta do histórico que gerou os cards (0 = nenhuma)
	}](w, r)
	if err != nil {
		return err
	}

	var ativos []estudo.TopicoResumido
	var card *estudo.Card
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		todos, err := estudo.TopicosResumidos(tx)
		if err != nil {
			return err
		}
		for _, t := range todos {
			if t.Status == "ativo" {
				ativos = append(ativos, t)
			}
		}
		card, err = s.cardOuNil(tx, p.CardID)
		return err
	})
	if err != nil {
		return err
	}

	dados, err := s.ia.CardsDoChat(r.Context(), p.Pergunta, p.Resposta, ativos, card)
	if err != nil {
		return err
	}

	var cards []estudo.Card
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		topicoID, err := s.topicoDoChat(tx, dados, ativos, card)
		if err != nil {
			return err
		}
		amanha := estudo.InicioDeAmanha()
		var ids []int64
		for _, c := range dados.Cards {
			id, err := estudo.InserirCard(tx, topicoID, c, "chat", amanha)
			if err != nil {
				return err
			}
			ids = append(ids, id)
		}
		if p.MensagemID != 0 {
			if err := estudo.LigarCards(tx, p.MensagemID, ids); err != nil {
				return err
			}
		}
		cards, err = estudo.CardsPorIDs(tx, ids)
		return err
	})
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"cards": naoNulo(cards)})
}

// topicoDoChat decide onde os cards do chat entram, nesta ordem: o tópico que a IA escolheu
// (se existir mesmo), um tópico novo sugerido por ela, o tópico do card aberto, ou "Dúvidas do chat".
func (s *Servidor) topicoDoChat(tx *sql.Tx, dados *ia.CardsChat, ativos []estudo.TopicoResumido, card *estudo.Card) (int64, error) {
	for _, t := range ativos {
		if t.ID == dados.TopicoID {
			return t.ID, nil
		}
	}
	novo := dados.NovoTopico
	if strings.TrimSpace(novo.Nome) != "" {
		area, icone := novo.Area, novo.Icone
		if strings.TrimSpace(area) == "" {
			area = "Geral"
		}
		if icone == "" {
			icone = "livro"
		}
		areaID, err := estudo.AreaPorNome(tx, area, icone)
		if err != nil {
			return 0, err
		}
		return estudo.TopicoPorNome(tx, areaID, novo.Nome, "", "ativo")
	}
	if card != nil {
		return card.TopicoID, nil
	}
	areaID, err := estudo.AreaPorNome(tx, "Geral", "livro")
	if err != nil {
		return 0, err
	}
	return estudo.TopicoPorNome(tx, areaID, "Dúvidas do chat", "", "ativo")
}
