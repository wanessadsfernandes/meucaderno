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

// PedidoSimulado é o que a entrevistadora sabe: a vaga, a empresa, os assuntos técnicos e a
// conversa até agora.
type PedidoSimulado struct {
	Vaga          string
	Empresa       string
	DescricaoVaga string
	Assuntos      []estudo.TopicoResumido
	Falas         []estudo.Fala
	Total         int
	JaFeitas      []string // perguntas principais dos simulados anteriores da preparação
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

// RetornoSimulado é o feedback do simulado: a avaliação geral e a de cada pergunta principal.
type RetornoSimulado struct {
	Geral estudo.AvaliacaoGeral `json:"geral"`
	Itens []ItemFeedback        `json:"itens"`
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
- Use the job description, when there is one, to pick the scenarios.
- If the subject is behavioural interview questions, write behavioural questions instead, with a guide to a strong answer (situation, what was done, result) as the answer, never facts about the candidate.`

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

// tipoEmIngles nomeia no roteiro da conversa os tipos de estudo.TipoDaPergunta.
var tipoEmIngles = map[string]string{
	estudo.PerguntaApresentacao:   "self-introduction",
	estudo.PerguntaComportamental: "behavioural",
	estudo.PerguntaTecnica:        "technical",
}

// conversaSimulado escreve as falas como um roteiro, numerando as perguntas principais e dizendo o tipo.
func conversaSimulado(falas []estudo.Fala) string {
	var b strings.Builder
	for _, f := range falas {
		switch {
		case f.Papel == "entrevistadora" && f.Aprofundamento:
			fmt.Fprintf(&b, "Interviewer (follow-up to question %d): %s\n", f.Pergunta, f.Texto)
		case f.Papel == "entrevistadora":
			fmt.Fprintf(&b, "Interviewer (question %d, %s): %s\n", f.Pergunta, tipoEmIngles[estudo.TipoDaPergunta(f.Pergunta)], f.Texto)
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

// trechoJaFeitas pede para não repetir as perguntas das entrevistas anteriores.
func trechoJaFeitas(perguntas []string) string {
	if len(perguntas) == 0 {
		return ""
	}
	return "\nQuestions from this candidate's previous mock interviews. Do not repeat them: pick other themes, or another angle or scenario of the same subject.\n- " +
		strings.Join(perguntas, "\n- ") + "\n"
}

func nomesTopicos(topicos []estudo.TopicoResumido) string {
	nomes := make([]string, len(topicos))
	for i, t := range topicos {
		nomes[i] = t.Nome
	}
	return strings.Join(nomes, ", ")
}

// oQuePerguntar diz o que a entrevistadora pergunta em cada tipo do roteiro.
var oQuePerguntar = map[string]string{
	estudo.PerguntaApresentacao: "the opener: ask the candidate to tell you about themselves and their path so far.",
	estudo.PerguntaComportamental: "a behavioural question: ask for a concrete past situation (teamwork, a conflict, a mistake, " +
		"learning something fast, a tight deadline, a hard decision) or their motivation for this company and role. Pick a theme not asked yet.",
	estudo.PerguntaTecnica: "a technical question on one of the technical subjects, preferring those not covered yet: a concept, " +
		"a scenario, a trade-off or a debugging case at the role's seniority. When it fits, build on something the candidate mentioned (a project, a tool).",
}

const comentarResposta = `Start by commenting, in one short sentence, on something specific the candidate just said, as a real interviewer would (no grade, no teaching), and bridge naturally to what comes next. `

// FalaEntrevistadora escreve a próxima fala do simulado. podeAprofundar diz se a pergunta atual
// ainda aceita uma de seguimento; sem ela, vem a próxima pergunta principal (do tipo que o roteiro
// manda) ou, na última (ultima), o encerramento.
func (c *Cliente) FalaEntrevistadora(ctx context.Context, p PedidoSimulado, podeAprofundar, ultima bool) (*FalaIA, error) {
	proxima := 1
	if len(p.Falas) > 0 {
		proxima = p.Falas[len(p.Falas)-1].Pergunta + 1
	}
	pergunta := fmt.Sprintf("question %d, %s", proxima, oQuePerguntar[estudo.TipoDaPergunta(proxima)])
	var tarefa string
	switch {
	case len(p.Falas) == 0:
		tarefa = `Open the interview: in one or two sentences, say hello and introduce yourself as part of the company's recruiting team (no personal name), mentioning the role. Then ask ` +
			pergunta + ` Set "aprofundar": false.`
	case ultima && podeAprofundar:
		tarefa = comentarResposta + `Then either:
- ask ONE follow-up that digs into it (set "aprofundar": true) when the answer was vague or skipped an important point; or
- close the interview, thanking the candidate in one sentence (set "aprofundar": false).`
	case ultima:
		tarefa = `The interview is over. Thank the candidate in one or two sentences. Set "aprofundar": false.`
	case podeAprofundar:
		tarefa = comentarResposta + `Then either:
- ask ONE follow-up that digs into the same question (set "aprofundar": true) when the answer was vague, skipped an important point or opens an interesting thread; or
- move on to ` + pergunta + ` (set "aprofundar": false).`
	default:
		tarefa = comentarResposta + `Then move on to ` + pergunta + ` Set "aprofundar": false.`
	}
	prompt := fmt.Sprintf(`You are an interviewer (a woman) from the recruiting team of %s, in a live job interview for the role: %s
%s
Infer the seniority from the role and the description (intern, junior, mid-level, senior...) and pitch every question at it: for an intern or junior, fundamentals, their projects and how they learn; for a senior, architecture, trade-offs and leading people.
Technical subjects of the role: %s
The interview has %d main questions, asked one at a time in the order the task gives. Never repeat a theme already asked.
%s
Conversation so far:
%s
%s

Speak like a real interviewer: warm, professional and natural. "texto" will be read aloud: plain sentences only, no Markdown, no lists, no code blocks; spell technical names as they are said. Keep it under 70 words.`,
		cmp.Or(p.Empresa, "the hiring company"), p.Vaga, trechoVaga(p.DescricaoVaga), nomesTopicos(p.Assuntos), p.Total, trechoJaFeitas(p.JaFeitas),
		cmp.Or(conversaSimulado(p.Falas), "(the interview has not started)"), tarefa)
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

// FeedbackSimulado avalia a entrevista como um todo e cada pergunta principal, com cards para treinar.
func (c *Cliente) FeedbackSimulado(ctx context.Context, p PedidoSimulado) (*RetornoSimulado, error) {
	prompt := fmt.Sprintf(`This was a mock job interview at %s for the role: %s
%s
Transcript (each main question is marked with its type):
%s
Technical subjects of the preparation:
%s
Evaluate as the interviewer would report to the hiring team, calibrated to the seniority of the role.

"geral": the interview as a whole, in Portuguese, speaking to the candidate ("você"):
- "fortes": 2 or 3 short points on what worked across the answers.
- "melhorar": 2 or 3 concrete improvement points (structure of the answers, concrete examples, clarity, length, how they handled what they did not know).

"itens": one for each main question the candidate answered (or skipped):
- "pergunta": its number; "enunciado": the question, shortened to one sentence.
- "classe": "forte", "medio" or "fraco".
  Technical: "forte" complete and well argued; "medio" right but missing something an interviewer expects; "fraco" wrong, very incomplete or skipped.
  Self-introduction and behavioural: "forte" a concrete, well-structured story (situation, what they did, result) that connects to the role; "medio" relevant but vague or missing the result; "fraco" generic, off-topic or skipped.
- "veredito": 2 to 4 words in Portuguese (e.g. "Forte", "Boa, faltou medir", "Precisa estudar").
- "resumo": one sentence on what worked or did not, citing the candidate's answer (follow-ups included).
- "faltou": what a strong answer would add, concretely (empty for "forte").
- "topico_id": for a technical question, the subject id it belongs to (-1 if none); -1 for self-introduction and behavioural.
- "nivel": the level of the main question on the scale; for self-introduction and behavioural, the seniority of the role (1 or 2 intern or junior, 3 mid-level, 4 or 5 senior).
- "cards": for "forte", exactly 2 cards: one going a step deeper (the follow-up an interviewer would ask next, one level above the question) and one fixing the answer (the question itself, with a well-organized model answer built from what the candidate said). For "medio" and "fraco", 1 to 3 cards that train exactly what was missing.
  For self-introduction and behavioural questions, the model answers organize the candidate's own story (situation, what they did, result, link to the role): never invent facts they did not tell, and mark in [brackets] what they still need to fill in.
Spoken answers were transcribed by the browser: ignore transcription mistakes and filler words.

%s

%s`, cmp.Or(p.Empresa, "a company"), p.Vaga, trechoVaga(p.DescricaoVaga), conversaSimulado(p.Falas), listaTopicos(p.Assuntos), escala, regrasCard)
	dados, err := gerarJSON[RetornoSimulado](ctx, c, prompt, c.modelo, "medium", 16000)
	if err != nil {
		return nil, err
	}
	dados.Geral.Fortes, dados.Geral.Melhorar = pontos(dados.Geral.Fortes), pontos(dados.Geral.Melhorar)
	for i := range dados.Itens {
		dados.Itens[i].Nivel = min(max(dados.Itens[i].Nivel, 1), 5)
		dados.Itens[i].Cards = estudo.LimparCards(dados.Itens[i].Cards, 2)
		dados.Itens[i].Cards = dados.Itens[i].Cards[:min(len(dados.Itens[i].Cards), 3)]
	}
	return dados, nil
}

// pontos limpa uma lista da avaliação geral: sem espaços nas pontas, sem itens vazios, no máximo 3.
func pontos(lista []string) []string {
	limpos := []string{}
	for _, p := range lista {
		if p = strings.TrimSpace(p); p != "" {
			limpos = append(limpos, p)
		}
	}
	return limpos[:min(len(limpos), 3)]
}
