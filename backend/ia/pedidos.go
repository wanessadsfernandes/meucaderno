package ia

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"meucaderno/backend/estudo"
)

// A tag de enum dos ícones se repete em vários structs porque tags precisam ser texto literal.

// Aula é o que a IA devolve para um assunto novo.
type Aula struct {
	Area   string            `json:"area" jsonschema:"description=area name"`
	Icone  string            `json:"icone" jsonschema:"enum=idioma,enum=redes,enum=banco,enum=terminal,enum=codigo,enum=seguranca,enum=nuvem,enum=livro"`
	Topico string            `json:"topico"`
	Aula   string            `json:"aula" jsonschema:"description=Markdown"`
	Cards  []estudo.CardNovo `json:"cards"`
}

// Trilha é uma sequência de tópicos sugerida para um objetivo.
type Trilha struct {
	Area  string       `json:"area"`
	Icone string       `json:"icone" jsonschema:"enum=idioma,enum=redes,enum=banco,enum=terminal,enum=codigo,enum=seguranca,enum=nuvem,enum=livro"`
	Itens []ItemTrilha `json:"itens"`
}

type ItemTrilha struct {
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
}

// Correcao é a correção de uma resposta escrita.
type Correcao struct {
	NotaSugerida      int     `json:"nota_sugerida"`
	Veredito          string  `json:"veredito"`
	Resumo            string  `json:"resumo"`
	Pontos            []Ponto `json:"pontos"`
	RespostaCorrigida string  `json:"resposta_corrigida"`
}

type Ponto struct {
	Tipo  string `json:"tipo" jsonschema:"enum=erro,enum=acerto"`
	Texto string `json:"texto"`
}

// CardsChat diz em que tópico os cards de uma pergunta do chat entram e quais são.
type CardsChat struct {
	TopicoID   int64             `json:"topico_id"`
	NovoTopico NovoTopico        `json:"novo_topico"`
	Cards      []estudo.CardNovo `json:"cards"`
}

type NovoTopico struct {
	Nome  string `json:"nome"`
	Area  string `json:"area"`
	Icone string `json:"icone" jsonschema:"enum=idioma,enum=redes,enum=banco,enum=terminal,enum=codigo,enum=seguranca,enum=nuvem,enum=livro"`
}

type listaCards struct {
	Cards []estudo.CardNovo `json:"cards"`
}

func listaAreas(areas []string) string {
	if len(areas) == 0 {
		return "(none yet)"
	}
	return strings.Join(areas, ", ")
}

// CriarAula escreve uma mini-aula e 5 cards de nível 1 para um assunto novo.
// Com areaFixa, o tópico já existe numa área e a IA não escolhe outra.
func (c *Cliente) CriarAula(ctx context.Context, assunto string, areas []string, areaFixa string) (*Aula, error) {
	areaTxt := fmt.Sprintf("Areas the learner already has: %s. Reuse one of them if the subject fits; "+
		"otherwise, create a short area name in Portuguese (e.g. Inglês, Redes, SQL, Linux, Python, Segurança).", listaAreas(areas))
	if areaFixa != "" {
		areaTxt = fmt.Sprintf("The area is %q.", areaFixa)
	}
	prompt := fmt.Sprintf(`The learner wants to learn: %s

	%s

	Do the following:
	1. "topico": a short, specific name for the topic (up to 5 words).
	2. "aula": a mini-lesson in Markdown that takes 2 to 3 minutes to read: the core idea, one or two concrete examples (a code block when it makes sense) and the points that usually cause confusion. No title at the top; use ### subheadings at most.
	3. "cards": 5 cards at levels 1 and 2 that reinforce the essentials of the lesson.

	%s

	%s`, assunto, areaTxt, escala, regrasCard)

	aula, err := gerarJSON[Aula](ctx, c, prompt, c.modelo, "medium", 12000)
	if err != nil {
		return nil, err
	}
	aula.Cards = estudo.LimparCards(aula.Cards, 1)
	if areaFixa != "" {
		aula.Area = areaFixa
	}
	return aula, nil
}

// SugerirTrilha propõe de 5 a 8 tópicos, do básico ao avançado.
func (c *Cliente) SugerirTrilha(ctx context.Context, objetivo string, areas, topicosExistentes []string) (*Trilha, error) {
	existentes := strings.Join(topicosExistentes, ", ")
	if existentes == "" {
		existentes = "(none)"
	}
	prompt := fmt.Sprintf(`The learner wants to build a study path for: %s

	Areas they already have: %s. Reuse one if it fits; otherwise, create a short area name in Portuguese.
	Topics they already have (do not repeat them): %s

	Suggest 5 to 8 topics in study order, from basic to advanced. Each item has "nome" (up to 5 words) and "descricao" (what it covers, up to 10 words, may list commands or keywords).`,
		objetivo, listaAreas(areas), existentes)
	return gerarJSON[Trilha](ctx, c, prompt, c.modelo, "low", 12000)
}

// GerarDesafios cria perguntas novas sobre um tópico já estudado, no nível atual dele.
func (c *Cliente) GerarDesafios(ctx context.Context, topico, area string, nivel int, existentes []string, quantidade int) ([]estudo.CardNovo, error) {
	if len(existentes) > 40 {
		existentes = existentes[len(existentes)-40:]
	}
	lista := "(none)"
	if len(existentes) > 0 {
		lista = "- " + strings.Join(existentes, "\n- ")
	}
	prompt := fmt.Sprintf(`Create %d NEW questions about the topic %q (area: %s).
	The learner is at level %d. Write questions at that level; if more than one is requested, the last one may be at level %d to push them upward.

	Questions they already have (do not repeat or rephrase these):
	%s

	%s

	%s`, quantidade, topico, area, nivel, min(5, nivel+1), lista, escala, regrasCard)

	dados, err := gerarJSON[listaCards](ctx, c, prompt, c.modelo, "medium", 12000)
	if err != nil {
		return nil, err
	}
	cards := estudo.LimparCards(dados.Cards, nivel)
	return cards[:min(len(cards), quantidade)], nil
}

// Corrigir avalia uma resposta escrita e sugere a nota (1 a 4).
func (c *Cliente) Corrigir(ctx context.Context, card *estudo.Card, resposta string) (*Correcao, error) {
	contexto := ""
	if card.Contexto != "" {
		contexto = "Context: " + card.Contexto
	}
	prompt := fmt.Sprintf(`Grade a student's answer like a caring teacher.

	Topic: %s (area: %s, level %d)
	Question: %s
	%s
	Model answer: %s

	Student's answer:
	%s

	Judge the content, not the wording: answers that differ from the model answer can still be correct.
	- "nota_sugerida": 1 = missed the essentials; 2 = partly right, with an important mistake; 3 = correct, with minor issues; 4 = correct and complete.
	- "veredito": 2 to 4 words (e.g. "Certo!", "Quase lá.", "Ainda não.").
	- "resumo": 1 or 2 sentences saying what drove the grade.
	- "pontos": 1 to 4 short remarks about the answer, each with "tipo" "erro" (what is missing or wrong, and how to fix it) or "acerto" (what is right).
	- "resposta_corrigida": the student's answer corrected, keeping their own style whenever possible.`,
		card.Topico, card.Area, card.Nivel, card.Pergunta, contexto, card.Resposta, resposta)

	corr, err := gerarJSON[Correcao](ctx, c, prompt, c.modeloCorrecao, "low", 6000)
	if err != nil {
		return nil, err
	}
	if corr.NotaSugerida < 1 || corr.NotaSugerida > 4 {
		corr.NotaSugerida = 2
	}
	if corr.Pontos == nil {
		corr.Pontos = []Ponto{}
	}
	return corr, nil
}

// CardsDoChat transforma uma pergunta do chat em 3 cards: a própria pergunta e 2 relacionadas.
func (c *Cliente) CardsDoChat(ctx context.Context, pergunta, resposta string, topicos []estudo.TopicoResumido, card *estudo.Card) (*CardsChat, error) {
	var lista strings.Builder
	for _, t := range topicos {
		fmt.Fprintf(&lista, "- id %d: %s (area %s, level %d)\n", t.ID, t.Nome, t.Area, t.Nivel)
	}
	if lista.Len() == 0 {
		lista.WriteString("(none)")
	}
	contexto := ""
	if card != nil {
		contexto = fmt.Sprintf("\nThe question was asked while the learner was reviewing a card from topic id %d (%q).", card.TopicoID, card.Topico)
	}
	if len([]rune(resposta)) > 6000 { // corta por caracteres para não partir um acento ao meio
		resposta = string([]rune(resposta)[:6000])
	}
	prompt := fmt.Sprintf(`The learner asked this question in the chat and got the answer below. Turn it into 3 review cards:
	the first is the question itself (rewritten as a card if needed) and the other 2 are related questions that help reinforce the subject.

	Question: %s

	Tutor's answer:
	%s
	%s

	Topics the learner already has:
	%s

	Pick the topic: if the question fits an existing topic, set "topico_id" to its id and leave "novo_topico" with empty strings.
	Otherwise, set "topico_id": -1 and fill in "novo_topico" (short name, existing or new area, icon).
	Use the level of the chosen topic (or 1 if it is new) to decide the card format.

	%s

	%s`, pergunta, resposta, contexto, lista.String(), escala, regrasCard)

	dados, err := gerarJSON[CardsChat](ctx, c, prompt, c.modelo, "low", 12000)
	if err != nil {
		return nil, err
	}
	dados.Cards = estudo.LimparCards(dados.Cards, 1)
	dados.Cards = dados.Cards[:min(len(dados.Cards), 3)]
	return dados, nil
}

// MensagemChat é uma fala da conversa: Papel "eu" (pessoa) ou "ia".
type MensagemChat struct {
	Papel string
	Texto string
}

// ResponderChat manda a conversa e chama escrever(pedaço) a cada trecho da resposta, à medida que chega.
func (c *Cliente) ResponderChat(ctx context.Context, mensagens []MensagemChat, card *estudo.Card, escrever func(string)) error {
	if os.Getenv("ANTHROPIC_API_KEY") == "" {
		return semChave()
	}
	sistemaTxt := sistemaChat
	if card != nil {
		sistemaTxt += fmt.Sprintf(`

		Card the learner is looking at right now (use it as context if the question is about it):
		Topic: %s (area: %s)
		Question: %s
		Expected answer: %s`, card.Topico, card.Area, card.Pergunta, card.Resposta)
	}

	historico := make([]anthropic.BetaMessageParam, 0, len(mensagens))
	for _, m := range mensagens {
		bloco := anthropic.NewBetaTextBlock(m.Texto)
		if m.Papel == "eu" {
			historico = append(historico, anthropic.NewBetaUserMessage(bloco))
		} else {
			historico = append(historico, anthropic.BetaMessageParam{
				OfAssistant: &anthropic.BetaAssistantMessageParam{Content: []anthropic.BetaContentBlockParamUnion{bloco}},
			})
		}
	}

	stream := c.api.Beta.Messages.NewStreaming(ctx, c.parametros(c.modelo, sistemaTxt, 8000, "medium", historico))
	defer stream.Close()
	var final anthropic.BetaMessage // acumula os eventos para saber o motivo da parada no fim
	for stream.Next() {
		evento := stream.Current()
		_ = final.Accumulate(evento)
		// Repassa só trechos de texto (ignora raciocínio e os outros eventos).
		if delta, ok := evento.AsAny().(anthropic.BetaRawContentBlockDeltaEvent); ok {
			if texto, ok := delta.Delta.AsAny().(anthropic.BetaTextDelta); ok {
				escrever(texto.Text)
			}
		}
	}
	if err := stream.Err(); err != nil {
		return traduzirErro(err)
	}
	if final.StopReason == anthropic.BetaStopReasonRefusal {
		return novoErro("A IA não quis responder a esta pergunta. Tente reformular.")
	}
	return nil
}
