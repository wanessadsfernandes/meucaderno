package ia

// Preparação para entrevista: assuntos da vaga, perguntas no estilo de entrevista, perguntas de
// um material, as falas da entrevistadora no simulado e o feedback no fim dele.

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"meucaderno/backend/estudo"
)

// AssuntoSugerido é um assunto para a preparação: um tópico que a pessoa já tem (TopicoID) ou um novo.
type AssuntoSugerido struct {
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
	Area      string `json:"area"`
	Icone     string `json:"icone" jsonschema:"enum=idioma,enum=redes,enum=banco,enum=terminal,enum=codigo,enum=seguranca,enum=nuvem,enum=livro"`
	TopicoID  int64  `json:"topico_id"`
}

type listaAssuntos struct {
	Assuntos []AssuntoSugerido `json:"assuntos"`
}

// PerguntaMaterial é uma pergunta tirada de um material, já com o assunto em que entra.
type PerguntaMaterial struct {
	TopicoID    int64           `json:"topico_id"`
	NovoAssunto NovoTopico      `json:"novo_assunto"`
	Card        estudo.CardNovo `json:"card"`
}

type listaPerguntasMaterial struct {
	Perguntas []PerguntaMaterial `json:"perguntas"`
}

// PedidoMaterialEntrevista é um material anexado à preparação. Modo "extrair" separa as perguntas
// que já estão nele; "criar" escreve perguntas sobre o conteúdo. Quantidade 0 = todas (até o teto).
type PedidoMaterialEntrevista struct {
	Texto       string
	Arquivo     []byte
	TipoArquivo string
	Modo        string
	Quantidade  int
	Foco        string
	TopicoID    int64 // 0: a IA distribui entre os assuntos
	Vaga        string
}

// FalaIA é a próxima fala da entrevistadora.
type FalaIA struct {
	Aprofundar bool   `json:"aprofundar"`
	Texto      string `json:"texto"`
}

// PedidoSimulado é o que a entrevistadora sabe: a vaga, os assuntos e a conversa até agora.
type PedidoSimulado struct {
	Vaga          string
	DescricaoVaga string
	Assuntos      []estudo.TopicoResumido
	Falas         []estudo.Fala
	Total         int
}

// ItemFeedback é o feedback de uma pergunta principal, com os cards das lacunas.
type ItemFeedback struct {
	Pergunta  int               `json:"pergunta"`
	Enunciado string            `json:"enunciado"`
	Veredito  string            `json:"veredito"`
	Classe    string            `json:"classe" jsonschema:"enum=forte,enum=medio,enum=fraco"`
	Resumo    string            `json:"resumo"`
	Faltou    string            `json:"faltou"`
	TopicoID  int64             `json:"topico_id"`
	Nivel     int               `json:"nivel"` // da pergunta, na escala: conta para o nível do tópico
	Cards     []estudo.CardNovo `json:"cards"`
}

type listaFeedback struct {
	Itens []ItemFeedback `json:"itens"`
}

const MaxPerguntasMaterial = 40

func listaTopicos(topicos []estudo.TopicoResumido) string {
	var b strings.Builder
	for _, t := range topicos {
		fmt.Fprintf(&b, "- id %d: %s (area %s, level %d)\n", t.ID, t.Nome, t.Area, t.Nivel)
	}
	if b.Len() == 0 {
		return "(none)"
	}
	return b.String()
}

func trechoVaga(descricao string) string {
	if descricao == "" {
		return ""
	}
	return fmt.Sprintf("\nJob description:\n<vaga>\n%s\n</vaga>\n", descricao)
}

// SugerirAssuntos propõe de 6 a 10 assuntos que costumam cair numa entrevista para a vaga.
func (c *Cliente) SugerirAssuntos(ctx context.Context, vaga, descricao string, areas []string, topicos []estudo.TopicoResumido) ([]AssuntoSugerido, error) {
	prompt := fmt.Sprintf(`The learner has a job interview for: %s
%s
List 6 to 10 subjects that are most likely to come up in this interview, the most important first.
Mix the core subjects of the role with the supporting ones (language, tools, databases, cloud...) the job asks for.

Topics the learner already studies:
%s
If a subject matches one of these topics, set "topico_id" to its id and copy its name and area. Otherwise set "topico_id": -1, a short name (up to 5 words), an area (reuse one of: %s; or create a short name in Portuguese) and an icon.
"descricao": what the interview usually asks about it, up to 12 words.`, vaga, trechoVaga(descricao), listaTopicos(topicos), listaAreas(areas))
	dados, err := gerarJSON[listaAssuntos](ctx, c, prompt, c.modelo, "low", 8000)
	if err != nil {
		return nil, err
	}
	return dados.Assuntos, nil
}

const regrasEntrevista = `Interview style:
- Ask what a technical interviewer for this role would ask: trade-offs, "how would you...", "what happens when...", debugging a scenario, comparing approaches, real-world cases. Avoid trivia that no interviewer asks.
- Use the job description, when there is one, to pick the scenarios.`

// PerguntasEntrevista cria perguntas de entrevista sobre um assunto, a partir do nível atual dele.
func (c *Cliente) PerguntasEntrevista(ctx context.Context, topico, area string, nivel int, vaga, descricao string,
	existentes []string, quantidade int) ([]estudo.CardNovo, error) {
	if len(existentes) > 60 {
		existentes = existentes[len(existentes)-60:]
	}
	lista := "(none)"
	if len(existentes) > 0 {
		lista = "- " + strings.Join(existentes, "\n- ")
	}
	prompt := fmt.Sprintf(`The learner is preparing for a job interview for: %s
%s
Create %d interview questions about the subject %q (area: %s).
The learner is at level %d on this subject: start there and climb, so that the last third of the questions is at level %d or above.

Questions they already have (do not repeat or rephrase these):
%s

%s

%s

%s`, vaga, trechoVaga(descricao), quantidade, topico, area, nivel, min(5, nivel+2), lista, regrasEntrevista, escala, regrasCard)
	dados, err := gerarJSON[listaCards](ctx, c, prompt, c.modelo, "medium", 16000)
	if err != nil {
		return nil, err
	}
	cards := estudo.LimparCards(dados.Cards, nivel)
	return cards[:min(len(cards), quantidade)], nil
}

// PerguntasDoMaterial tira perguntas de entrevista de um material e diz em que assunto cada uma entra.
func (c *Cliente) PerguntasDoMaterial(ctx context.Context, p PedidoMaterialEntrevista, assuntos []estudo.TopicoResumido) ([]PerguntaMaterial, error) {
	blocos := blocosDoArquivo(p.Arquivo, p.TipoArquivo)
	var b strings.Builder
	if p.Arquivo != nil {
		b.WriteString("The file above is material the learner attached to prepare for a job interview.\n")
	}
	if p.Texto != "" {
		fmt.Fprintf(&b, "Material the learner attached to prepare for a job interview:\n<material>\n%s\n</material>\n", p.Texto)
	}
	fmt.Fprintf(&b, "The interview is for: %s\n\n", p.Vaga)
	quantas := fmt.Sprintf("up to %d", MaxPerguntasMaterial)
	if p.Quantidade > 0 {
		quantas = fmt.Sprintf("up to %d", p.Quantidade)
	}
	if p.Modo == "extrair" {
		fmt.Fprintf(&b, `The material is a list of interview questions. Extract them (%s), one card per question, keeping each question's meaning.
Write the expected answer yourself: what a strong candidate would say. Skip anything that is not a question for this kind of interview.
`, quantas)
	} else {
		fmt.Fprintf(&b, `Create interview questions (%s) about what is in the material. Use ONLY what is in it; cover the most important ideas without repeating one.
`, quantas)
	}
	if p.Foco != "" {
		fmt.Fprintf(&b, "The learner asked for this focus: %s\n", p.Foco)
	}
	if p.TopicoID > 0 {
		fmt.Fprintf(&b, "\nAll questions go to the subject id %d: set \"topico_id\" to %d and leave \"novo_assunto\" with empty strings.\n", p.TopicoID, p.TopicoID)
	} else {
		fmt.Fprintf(&b, `
Subjects of the preparation:
%s
For each question, set "topico_id" to the subject it belongs to and leave "novo_assunto" with empty strings.
If it fits none of them, set "topico_id": -1 and fill in "novo_assunto" (short name, area, icon); questions about the same new subject share the same name.
`, listaTopicos(assuntos))
	}
	fmt.Fprintf(&b, "\n%s\n\n%s\n\n%s", regrasEntrevista, escala, regrasCard)
	blocos = append(blocos, anthropic.NewBetaTextBlock(b.String()))

	dados, err := gerarJSONComBlocos[listaPerguntasMaterial](ctx, c, blocos, c.modelo, "medium", 32000)
	if err != nil {
		return nil, err
	}
	bons := []PerguntaMaterial{}
	for _, pm := range dados.Perguntas {
		if card, ok := pm.Card.Limpo(2); ok {
			pm.Card = card
			bons = append(bons, pm)
		}
	}
	limite := MaxPerguntasMaterial
	if p.Quantidade > 0 {
		limite = p.Quantidade
	}
	return bons[:min(len(bons), limite)], nil
}

// conversaSimulado escreve as falas como um roteiro, numerando as perguntas principais.
func conversaSimulado(falas []estudo.Fala) string {
	var b strings.Builder
	for _, f := range falas {
		switch {
		case f.Papel == "entrevistadora" && f.Aprofundamento:
			fmt.Fprintf(&b, "Interviewer (follow-up to question %d): %s\n", f.Pergunta, f.Texto)
		case f.Papel == "entrevistadora":
			fmt.Fprintf(&b, "Interviewer (question %d): %s\n", f.Pergunta, f.Texto)
		case f.NaoSei:
			b.WriteString("Candidate: (said they do not know)\n")
		case f.Falada:
			fmt.Fprintf(&b, "Candidate (spoken, transcribed): %s\n", f.Texto)
		default:
			fmt.Fprintf(&b, "Candidate: %s\n", f.Texto)
		}
	}
	return b.String()
}

func nomesTopicos(topicos []estudo.TopicoResumido) string {
	nomes := make([]string, len(topicos))
	for i, t := range topicos {
		nomes[i] = t.Nome
	}
	return strings.Join(nomes, ", ")
}

// FalaEntrevistadora escreve a próxima fala do simulado. podeAprofundar diz se a pergunta atual
// ainda aceita uma de seguimento; sem ela, vem a próxima pergunta principal ou, na última
// (ultima), o encerramento.
func (c *Cliente) FalaEntrevistadora(ctx context.Context, p PedidoSimulado, podeAprofundar, ultima bool) (*FalaIA, error) {
	proxima := 1
	if len(p.Falas) > 0 {
		proxima = p.Falas[len(p.Falas)-1].Pergunta + 1
	}
	var tarefa string
	switch {
	case len(p.Falas) == 0:
		tarefa = `Open the interview: greet the candidate in one short sentence and ask question 1. Set "aprofundar": false.`
	case ultima && podeAprofundar:
		tarefa = `This was the last main question. React to the answer in at most one short sentence (no grade, no teaching). Then either:
- ask ONE follow-up that digs into it (set "aprofundar": true) when the answer was vague or skipped an important point; or
- close the interview, thanking the candidate in one sentence (set "aprofundar": false).`
	case ultima:
		tarefa = `The interview is over. Thank the candidate in one or two sentences. Set "aprofundar": false.`
	case podeAprofundar:
		tarefa = fmt.Sprintf(`React to the last answer in at most one short sentence (no grade, no teaching). Then either:
- ask ONE follow-up that digs into the same question (set "aprofundar": true) when the answer was vague, skipped an important point or opens an interesting thread; or
- move on to question %d (set "aprofundar": false).`, proxima)
	default:
		tarefa = fmt.Sprintf(`React to the last answer in at most one short sentence (no grade, no teaching) and ask question %d. Set "aprofundar": false.`, proxima)
	}
	prompt := fmt.Sprintf(`You are the interviewer (a woman, friendly but demanding) in a mock technical interview for: %s
%s
Subjects to cover across the interview, varying them: %s
The interview has %d main questions. Mix technical depth, scenarios and trade-offs; at most one behavioural question.

Conversation so far:
%s
%s

"texto" will be read aloud: plain sentences only, no Markdown, no lists, no code blocks; spell technical names as they are said. Keep it under 70 words.`,
		p.Vaga, trechoVaga(p.DescricaoVaga), nomesTopicos(p.Assuntos), p.Total, cmp.Or(conversaSimulado(p.Falas), "(the interview has not started)"), tarefa)
	fala, err := gerarJSON[FalaIA](ctx, c, prompt, c.modelo, "low", 4000)
	if err != nil {
		return nil, err
	}
	fala.Texto = strings.TrimSpace(fala.Texto)
	fala.Aprofundar = fala.Aprofundar && podeAprofundar
	if fala.Texto == "" {
		return nil, novoErro("A IA não escreveu a próxima pergunta. Tente de novo.")
	}
	return fala, nil
}

// FeedbackSimulado avalia cada pergunta principal e escreve cards para as lacunas.
func (c *Cliente) FeedbackSimulado(ctx context.Context, p PedidoSimulado) ([]ItemFeedback, error) {
	prompt := fmt.Sprintf(`This was a mock technical interview for: %s
%s
Transcript:
%s
Subjects of the preparation:
%s
For each main question the candidate answered (or skipped), write an item:
- "pergunta": its number; "enunciado": the question, shortened to one sentence.
- "classe": "forte" (complete and well argued), "medio" (right but missing something an interviewer expects) or "fraco" (wrong, very incomplete or skipped).
- "veredito": 2 to 4 words in Portuguese (e.g. "Forte", "Boa, faltou medir", "Precisa estudar").
- "resumo": one sentence on what worked or did not, citing the candidate's answer (follow-ups included).
- "faltou": what a strong answer would add, concretely (empty for "forte").
- "topico_id": the subject id the question belongs to (-1 if none).
- "nivel": the level of the main question on the scale.
- "cards": for "forte", exactly 2 cards: one going a step deeper (the follow-up an interviewer would ask next, one level above the question) and one fixing the answer (the question itself, with a well-organized model answer built from what the candidate said). For "medio" and "fraco", 1 to 3 cards that train exactly what was missing.
Spoken answers were transcribed by the browser: ignore transcription mistakes and filler words.

%s

%s`, p.Vaga, trechoVaga(p.DescricaoVaga), conversaSimulado(p.Falas), listaTopicos(p.Assuntos), escala, regrasCard)
	dados, err := gerarJSON[listaFeedback](ctx, c, prompt, c.modelo, "medium", 16000)
	if err != nil {
		return nil, err
	}
	for i := range dados.Itens {
		dados.Itens[i].Nivel = min(max(dados.Itens[i].Nivel, 1), 5)
		dados.Itens[i].Cards = estudo.LimparCards(dados.Itens[i].Cards, 2)
		dados.Itens[i].Cards = dados.Itens[i].Cards[:min(len(dados.Itens[i].Cards), 3)]
	}
	return dados.Itens, nil
}
