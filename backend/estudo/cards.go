package estudo

import (
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// CardNovo é um card antes de ir para o banco, no formato que a IA escreve (as tags jsonschema
// definem o schema pedido à IA).
type CardNovo struct {
	Tipo       string   `json:"tipo" jsonschema:"enum=flash,enum=multipla,enum=aberta"`
	Pergunta   string   `json:"pergunta"`
	Contexto   string   `json:"contexto"`
	Resposta   string   `json:"resposta"`
	Opcoes     []string `json:"opcoes"`
	Correta    int      `json:"correta"`
	Explicacao string   `json:"explicacao"`
	Nivel      int      `json:"nivel"`
}

// Limpo corrige o que a IA pode ter errado no formato. O segundo valor diz se o card serve.
func (c CardNovo) Limpo(nivelPadrao int) (CardNovo, bool) {
	c.Pergunta = strings.TrimSpace(c.Pergunta)
	c.Resposta = strings.TrimSpace(c.Resposta)
	c.Contexto = strings.TrimSpace(c.Contexto)
	c.Explicacao = strings.TrimSpace(c.Explicacao)
	if c.Pergunta == "" || c.Resposta == "" {
		return c, false
	}
	if c.Tipo != "flash" && c.Tipo != "multipla" && c.Tipo != "aberta" {
		c.Tipo = "flash"
	}
	// Tira as alternativas vazias e reaponta "correta" para a posição nova (-1 se a certa era vazia).
	opcoes, correta := []string{}, -1
	for i, o := range c.Opcoes {
		if o = strings.TrimSpace(o); o != "" {
			if i == c.Correta {
				correta = len(opcoes)
			}
			opcoes = append(opcoes, o)
		}
	}
	c.Opcoes, c.Correta = opcoes, correta
	if c.Tipo == "multipla" && (len(opcoes) < 2 || len(opcoes) > MaxOpcoes || correta < 0) {
		c.Tipo = "flash" // múltipla escolha mal formada vira card de virar
	}
	if c.Tipo != "multipla" {
		c.Opcoes, c.Correta = []string{}, -1
	}
	if c.Nivel == 0 {
		c.Nivel = nivelPadrao
	}
	c.Nivel = min(5, max(1, c.Nivel))
	return c, true
}

// LimparCards aplica Limpo numa lista e descarta os que não servem.
func LimparCards(cards []CardNovo, nivelPadrao int) []CardNovo {
	bons := []CardNovo{}
	for _, c := range cards {
		if limpo, ok := c.Limpo(nivelPadrao); ok {
			bons = append(bons, limpo)
		}
	}
	return bons
}

// Card é um card como o frontend recebe: com o tópico, a área e os intervalos de cada nota.
type Card struct {
	ID          int64             `json:"id"`
	TopicoID    int64             `json:"topico_id"`
	Topico      string            `json:"topico"`
	TopicoNivel int               `json:"topico_nivel"`
	AreaID      int64             `json:"area_id"`
	Area        string            `json:"area"`
	Slot        int               `json:"slot"`
	Icone       string            `json:"icone"`
	Tipo        string            `json:"tipo"`
	Pergunta    string            `json:"pergunta"`
	Contexto    string            `json:"contexto"`
	Resposta    string            `json:"resposta"`
	Opcoes      []string          `json:"opcoes"`
	Correta     int               `json:"correta"`
	Explicacao  string            `json:"explicacao"`
	Nivel       int               `json:"nivel"`
	Origem      string            `json:"origem"`
	Novo        bool              `json:"novo"`
	Intervalos  map[string]string `json:"intervalos"`
	// IntervalosTeoria: os mesmos, se a teoria for aberta antes de responder (só com ela liberada).
	IntervalosTeoria map[string]string `json:"intervalos_teoria,omitempty"`
	// Etapa no contador da sessão: "novo", "aprendendo" (passos de minutos) ou "revisao" (em dias).
	Etapa          string `json:"etapa"`
	TeoriaLiberada bool   `json:"teoria_liberada"`
	Entrevista     bool   `json:"entrevista"` // pergunta no estilo de entrevista (da preparação)

	estadoFSRS      string
	corretaOriginal int    // índice da certa em "opcoes" como estão gravadas (Correta é o da tela)
	entrevistaEm    string // dia da entrevista, se o tópico está na preparação ativa ("" se não)
}

const selectCard = `
SELECT c.id, c.topico_id, t.nome, t.nivel, t.area_id, a.nome, a.slot, a.icone,
       c.tipo, c.pergunta, COALESCE(c.contexto, ''), c.resposta, COALESCE(c.opcoes, '[]'),
       COALESCE(c.correta, -1), COALESCE(c.explicacao, ''), c.nivel, c.origem, c.novo, c.fsrs, COALESCE(c.ordem, ''),
       c.entrevista, COALESCE((SELECT p.data_entrevista FROM preparacao_topicos pt
           JOIN preparacoes p ON p.id = pt.preparacao_id WHERE pt.topico_id = c.topico_id AND p.ativa = 1), '')
FROM cards c JOIN topicos t ON t.id = c.topico_id JOIN areas a ON a.id = t.area_id`

// linha aceita *sql.Row e *sql.Rows.
type linha interface {
	Scan(dest ...any) error
}

func lerCard(l linha, ref time.Time) (Card, error) {
	var c Card
	var opcoes, ordem string
	err := l.Scan(&c.ID, &c.TopicoID, &c.Topico, &c.TopicoNivel, &c.AreaID, &c.Area, &c.Slot, &c.Icone,
		&c.Tipo, &c.Pergunta, &c.Contexto, &c.Resposta, &opcoes,
		&c.Correta, &c.Explicacao, &c.Nivel, &c.Origem, &c.Novo, &c.estadoFSRS, &ordem, &c.Entrevista, &c.entrevistaEm)
	if err != nil {
		return c, err
	}
	if json.Unmarshal([]byte(opcoes), &c.Opcoes) != nil || c.Opcoes == nil {
		c.Opcoes = []string{} // [] no JSON, não null
	}
	c.aplicarOrdem(ordem)
	c.Intervalos = previsoes(c.estadoFSRS, ref, false, c.entrevistaEm)
	c.TeoriaLiberada = TeoriaLiberada(c.TopicoNivel)
	if c.TeoriaLiberada {
		c.IntervalosTeoria = previsoes(c.estadoFSRS, ref, true, c.entrevistaEm)
	}
	switch {
	case c.Novo:
		c.Etapa = "novo"
	case lerEstadoFSRS(c.estadoFSRS).emAprendizagem():
		c.Etapa = "aprendendo"
	default:
		c.Etapa = "revisao"
	}
	return c, nil
}

func consultarCards(tx *sql.Tx, consulta string, args ...any) ([]Card, error) {
	linhas, err := tx.Query(consulta, args...)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	ref := agora()
	cards := []Card{}
	for linhas.Next() {
		c, err := lerCard(linhas, ref)
		if err != nil {
			return nil, err
		}
		cards = append(cards, c)
	}
	return cards, linhas.Err()
}

// InserirCard grava um card novo. due zero significa "vence agora".
func InserirCard(tx *sql.Tx, topicoID int64, c CardNovo, origem string, due time.Time) (int64, error) {
	if due.IsZero() {
		due = agora()
	}
	opcoes, _ := json.Marshal(c.Opcoes)
	res, err := tx.Exec(`
		INSERT INTO cards (topico_id, tipo, pergunta, contexto, resposta, opcoes, correta, explicacao, nivel, origem, fsrs, due, ordem)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		topicoID, c.Tipo, c.Pergunta, c.Contexto, c.Resposta, string(opcoes), c.Correta, c.Explicacao, c.Nivel,
		origem, estadoFSRSNovo(due), instante(due), ordemInicial(c))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// ObterCard devolve ErrNaoEncontrado se o id não existe.
func ObterCard(tx *sql.Tx, id int64) (*Card, error) {
	c, err := lerCard(tx.QueryRow(selectCard+" WHERE c.id = ?", id), agora())
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNaoEncontrado
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// CardsPorIDs busca vários cards de uma vez, ordenados por id.
func CardsPorIDs(tx *sql.Tx, ids []int64) ([]Card, error) {
	if len(ids) == 0 {
		return []Card{}, nil
	}
	marcas, args := marcadores(ids)
	return consultarCards(tx, selectCard+" WHERE c.id IN ("+marcas+") ORDER BY c.id", args...)
}

// EditarCard troca a pergunta e a resposta de um card (o resto, inclusive o agendamento, fica).
func EditarCard(tx *sql.Tx, id int64, pergunta, resposta string) error {
	res, err := tx.Exec("UPDATE cards SET pergunta = ?, resposta = ? WHERE id = ?",
		strings.TrimSpace(pergunta), strings.TrimSpace(resposta), id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNaoEncontrado
	}
	return nil
}

// ExcluirCards apaga os cards (usado pelo "Desfazer" do chat).
func ExcluirCards(tx *sql.Tx, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	marcas, args := marcadores(ids)
	_, err := tx.Exec("DELETE FROM cards WHERE id IN ("+marcas+")", args...)
	return err
}

// PerguntasDoTopico lista as perguntas já existentes, para a IA não repetir.
func PerguntasDoTopico(tx *sql.Tx, topicoID int64) ([]string, error) {
	linhas, err := tx.Query("SELECT pergunta FROM cards WHERE topico_id = ? ORDER BY id", topicoID)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	perguntas := []string{}
	for linhas.Next() {
		var p string
		if err := linhas.Scan(&p); err != nil {
			return nil, err
		}
		perguntas = append(perguntas, p)
	}
	return perguntas, linhas.Err()
}

// marcadores monta "?,?,?" e a lista de argumentos para um IN (...).
func marcadores(ids []int64) (string, []any) {
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	return strings.TrimSuffix(strings.Repeat("?,", len(ids)), ","), args
}
