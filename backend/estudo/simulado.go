package estudo

// Simulado de entrevista: a entrevistadora (a IA) faz Total perguntas principais, seguindo o roteiro
// de TipoDaPergunta, e pode aprofundar cada uma uma vez. No fim vem uma avaliação geral, e cada
// resposta ganha um feedback, conta como uma resposta do assunto (acerto, prontidão e nível) e vira
// cards: as fortes para aprofundar e fixar, as outras para as lacunas.

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// TotaisSimulado são as durações que a tela oferece (em perguntas principais).
var TotaisSimulado = []int{5, 8, 12}

// Fala é uma vez de falar no simulado. Pergunta é o número da pergunta principal a que ela pertence.
type Fala struct {
	Papel          string `json:"papel"` // "entrevistadora" ou "eu"
	Texto          string `json:"texto"`
	Pergunta       int    `json:"pergunta"`
	Aprofundamento bool   `json:"aprofundamento,omitempty"` // pergunta de seguimento da entrevistadora
	NaoSei         bool   `json:"nao_sei,omitempty"`
	Falada         bool   `json:"falada,omitempty"` // a resposta veio por voz (transcrita)
	Fim            bool   `json:"fim,omitempty"`    // a entrevistadora encerrou: não há mais perguntas
}

// Tipos de pergunta do roteiro do simulado.
const (
	PerguntaApresentacao   = "apresentacao"
	PerguntaComportamental = "comportamental"
	PerguntaTecnica        = "tecnica"
)

// TipoDaPergunta é o roteiro: a 1ª pergunta é a apresentação; depois, uma comportamental a cada
// três (a 3ª, a 6ª...); as outras são técnicas.
func TipoDaPergunta(n int) string {
	switch {
	case n == 1:
		return PerguntaApresentacao
	case n%3 == 0:
		return PerguntaComportamental
	}
	return PerguntaTecnica
}

// RetornoResposta é o feedback de uma pergunta principal.
type RetornoResposta struct {
	Pergunta  int    `json:"pergunta"`
	Enunciado string `json:"enunciado"`
	Veredito  string `json:"veredito"`
	Classe    string `json:"classe"` // "forte", "medio" ou "fraco"
	Resumo    string `json:"resumo"`
	Faltou    string `json:"faltou"`
	TopicoID  int64  `json:"topico_id"` // 0: a pergunta não é de nenhum assunto (fica fora da avaliação)
	Topico    string `json:"topico"`
	Nivel     int    `json:"nivel"` // da pergunta, na escala
	Cards     int    `json:"cards"`
}

// notaDaClasse é a nota com que cada resposta entra nas revisões do assunto: forte e média acertam.
// Classe desconhecida fica com 0: conta como para estudar e fica fora da avaliação.
var notaDaClasse = map[string]int{"forte": 4, "medio": 3, "fraco": 1}

// AvaliacaoGeral é a entrevista como um todo: o que funcionou e o que melhorar.
type AvaliacaoGeral struct {
	Fortes   []string `json:"fortes"`
	Melhorar []string `json:"melhorar"`
}

type FeedbackSimulado struct {
	Geral       AvaliacaoGeral    `json:"geral"`
	Itens       []RetornoResposta `json:"itens"`
	Boas        int               `json:"boas"` // respostas fortes ou boas
	ParaEstudar int               `json:"para_estudar"`
	Cards       int               `json:"cards"`
	Minutos     int               `json:"minutos"`
}

type Simulado struct {
	ID         int64             `json:"id"`
	Total      int               `json:"total"`
	Falas      []Fala            `json:"falas"`
	Feedback   *FeedbackSimulado `json:"feedback"`
	IniciadoEm string            `json:"iniciado_em"`
	Encerrado  bool              `json:"encerrado"` // já tem feedback
	Terminou   bool              `json:"terminou"`  // a entrevista acabou e espera o feedback
}

// PerguntaAtual é o número da pergunta principal em andamento.
func (s *Simulado) PerguntaAtual() int {
	if len(s.Falas) == 0 {
		return 0
	}
	return s.Falas[len(s.Falas)-1].Pergunta
}

// Aprofundou diz se a entrevistadora já fez a pergunta de seguimento da pergunta atual.
func (s *Simulado) Aprofundou() bool {
	for _, f := range s.Falas {
		if f.Pergunta == s.PerguntaAtual() && f.Aprofundamento {
			return true
		}
	}
	return false
}

// Esperando diz se a última fala é da entrevistadora (falta a resposta).
func (s *Simulado) Esperando() bool {
	return len(s.Falas) > 0 && s.Falas[len(s.Falas)-1].Papel == "entrevistadora"
}

// CriarSimulado começa um simulado com a primeira pergunta.
func CriarSimulado(tx *sql.Tx, preparacaoID int64, total int, primeira string) (*Simulado, error) {
	falas, _ := json.Marshal([]Fala{{Papel: "entrevistadora", Texto: primeira, Pergunta: 1}})
	res, err := tx.Exec("INSERT INTO simulados (preparacao_id, total, falas, iniciado_em) VALUES (?, ?, ?, ?)",
		preparacaoID, total, string(falas), instante(agora()))
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return ObterSimulado(tx, id)
}

const selectSimulado = "SELECT id, total, falas, COALESCE(feedback, ''), iniciado_em, encerrado_em IS NOT NULL FROM simulados"

func lerSimulado(l linha) (*Simulado, error) {
	var s Simulado
	var falas, feedback string
	if err := l.Scan(&s.ID, &s.Total, &falas, &feedback, &s.IniciadoEm, &s.Encerrado); err != nil {
		return nil, err
	}
	if json.Unmarshal([]byte(falas), &s.Falas) != nil || s.Falas == nil {
		s.Falas = []Fala{}
	}
	s.Terminou = len(s.Falas) > 0 && s.Falas[len(s.Falas)-1].Fim
	if feedback != "" {
		s.Feedback = &FeedbackSimulado{}
		if json.Unmarshal([]byte(feedback), s.Feedback) != nil {
			s.Feedback = nil
		}
	}
	return &s, nil
}

// ObterSimulado devolve ErrNaoEncontrado se o simulado não existe ou não é da preparação ativa.
// MaxPerguntasJaFeitas limita quantas perguntas dos outros simulados vão para a entrevistadora.
const MaxPerguntasJaFeitas = 60

// PerguntasJaFeitas lista as perguntas principais dos outros simulados da preparação, das mais
// recentes para as mais antigas, para a entrevistadora não repetir. A apresentação fica de fora:
// ela abre toda entrevista.
func PerguntasJaFeitas(tx *sql.Tx, preparacaoID, exceto int64) ([]string, error) {
	linhas, err := tx.Query(selectSimulado+" WHERE preparacao_id = ? AND id <> ? ORDER BY id DESC", preparacaoID, exceto)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	perguntas := []string{}
	for linhas.Next() {
		s, err := lerSimulado(linhas)
		if err != nil {
			return nil, err
		}
		for _, f := range s.Falas {
			if f.Papel == "entrevistadora" && !f.Aprofundamento && !f.Fim && f.Pergunta > 1 {
				perguntas = append(perguntas, f.Texto)
			}
		}
	}
	return perguntas[:min(len(perguntas), MaxPerguntasJaFeitas)], linhas.Err()
}

func ObterSimulado(tx *sql.Tx, id int64) (*Simulado, error) {
	s, err := lerSimulado(tx.QueryRow(selectSimulado+
		" WHERE id = ? AND preparacao_id IN (SELECT id FROM preparacoes WHERE ativa = 1)", id))
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNaoEncontrado
	}
	return s, err
}

// SalvarFalas troca as falas do simulado, que não pode estar encerrado nem ter mudado desde que
// foi lido com "antes" falas (duas abas respondendo juntas): nesses casos devolve ErrInvalido.
func SalvarFalas(tx *sql.Tx, id int64, antes int, falas []Fala) error {
	texto, _ := json.Marshal(falas)
	res, err := tx.Exec("UPDATE simulados SET falas = ? WHERE id = ? AND encerrado_em IS NULL AND json_array_length(falas) = ?",
		string(texto), id, antes)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrInvalido
	}
	return nil
}

// DescartarSimulado apaga um simulado ainda sem feedback.
func DescartarSimulado(tx *sql.Tx, id int64) error {
	res, err := tx.Exec("DELETE FROM simulados WHERE id = ? AND encerrado_em IS NULL", id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNaoEncontrado
	}
	return nil
}

// Respondeu diz se a pessoa respondeu (ou pulou) alguma pergunta.
func (s *Simulado) Respondeu() bool {
	return slices.ContainsFunc(s.Falas, func(f Fala) bool { return f.Papel == "eu" })
}

// respostaDa junta o que a pessoa respondeu na pergunta principal n (seguimento incluído); nil se
// ela só disse que não sabia.
func (s *Simulado) respostaDa(n int) *string {
	var partes []string
	for _, f := range s.Falas {
		if f.Papel == "eu" && f.Pergunta == n && !f.NaoSei {
			partes = append(partes, f.Texto)
		}
	}
	if len(partes) == 0 {
		return nil
	}
	texto := strings.Join(partes, "\n\n")
	return &texto
}

// avaliarRespostas grava cada resposta com assunto como uma revisão dele, numa sessão "simulado",
// e aplica o acerto ou erro ao nível do tópico, como uma resposta de card.
func avaliarRespostas(tx *sql.Tx, s *Simulado, itens []RetornoResposta) error {
	sessao := fmt.Sprintf("simulado-%d", s.ID)
	ref, hojeTxt := instante(agora()), dia(hoje())
	for _, it := range itens {
		nota, ok := notaDaClasse[it.Classe]
		if it.TopicoID == 0 || !ok {
			continue
		}
		// A sessão nasce com a primeira resposta avaliada: sem nenhuma, não fica sessão vazia.
		_, err := tx.Exec("INSERT OR IGNORE INTO sessoes_estudo (id, tipo, iniciada_em) VALUES (?, 'simulado', ?)", sessao, s.IniciadoEm)
		if err != nil {
			return err
		}
		_, err = tx.Exec(`INSERT INTO revisoes (topico_id, nota, nivel, resposta_usuario, revisado_em, dia, sessao_id)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, it.TopicoID, nota, it.Nivel, s.respostaDa(it.Pergunta), ref, hojeTxt, sessao)
		if err != nil {
			return err
		}
		if _, _, err := atualizarNivelDoTopico(tx, it.TopicoID, it.Nivel, nota >= 3, hojeTxt); err != nil {
			return err
		}
	}
	return nil
}

// EncerrarSimulado grava o feedback, já com as contas do resumo, e a avaliação das respostas.
func EncerrarSimulado(tx *sql.Tx, s *Simulado, geral AvaliacaoGeral, itens []RetornoResposta) (*FeedbackSimulado, error) {
	f := &FeedbackSimulado{Geral: geral, Itens: itens}
	for _, it := range itens {
		if notaDaClasse[it.Classe] >= 3 {
			f.Boas++
		} else {
			f.ParaEstudar++
		}
		f.Cards += it.Cards
	}
	fim := agora()
	f.Minutos = max(1, int(fim.Sub(lerInstante(s.IniciadoEm))/time.Minute))
	texto, _ := json.Marshal(f)
	res, err := tx.Exec("UPDATE simulados SET feedback = ?, encerrado_em = ? WHERE id = ? AND encerrado_em IS NULL",
		string(texto), instante(fim), s.ID)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrInvalido
	}
	if err := avaliarRespostas(tx, s, itens); err != nil {
		return nil, err
	}
	return f, nil
}

// ResumoSimulado é uma linha da lista de simulados feitos.
type ResumoSimulado struct {
	ID         int64  `json:"id"`
	IniciadoEm string `json:"iniciado_em"`
	Respostas  int    `json:"respostas"`
	Boas       int    `json:"boas"`
}

// SimuladosDaPreparacao lista os encerrados (o mais recente primeiro) e devolve o aberto, se houver.
func SimuladosDaPreparacao(tx *sql.Tx, preparacaoID int64) ([]ResumoSimulado, *Simulado, error) {
	linhas, err := tx.Query(selectSimulado+" WHERE preparacao_id = ? ORDER BY id DESC", preparacaoID)
	if err != nil {
		return nil, nil, err
	}
	defer linhas.Close()
	lista := []ResumoSimulado{}
	var aberto *Simulado
	for linhas.Next() {
		s, err := lerSimulado(linhas)
		if err != nil {
			return nil, nil, err
		}
		switch {
		case !s.Encerrado && aberto == nil:
			aberto = s
		case s.Feedback != nil:
			lista = append(lista, ResumoSimulado{ID: s.ID, IniciadoEm: s.IniciadoEm,
				Respostas: len(s.Feedback.Itens), Boas: s.Feedback.Boas})
		}
	}
	return lista, aberto, linhas.Err()
}
