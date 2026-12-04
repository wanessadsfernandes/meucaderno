package estudo

import (
	"database/sql"
	"errors"
	"strings"
)

// AreaPorNome devolve o id da área, criando se ainda não existir. O slot (ordem de criação)
// fixa a cor da área na paleta.
func AreaPorNome(tx *sql.Tx, nome, icone string) (int64, error) {
	nome = strings.TrimSpace(nome)
	if nome == "" {
		nome = "Geral"
	}
	if icone == "" {
		icone = "livro"
	}
	var id int64
	err := tx.QueryRow("SELECT id FROM areas WHERE nome = ?", nome).Scan(&id)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	var slot int
	if err := tx.QueryRow("SELECT COUNT(*) FROM areas").Scan(&slot); err != nil {
		return 0, err
	}
	res, err := tx.Exec("INSERT INTO areas (nome, slot, icone) VALUES (?, ?, ?)", nome, slot, icone)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// TopicoPorNome devolve o id do tópico na área, criando se preciso. status é "fila" (veio de
// uma trilha e ainda não começou) ou "ativo" (ativa também um tópico que já existia na fila).
func TopicoPorNome(tx *sql.Tx, areaID int64, nome, descricao, status string) (int64, error) {
	nome = strings.TrimSpace(nome)
	var id int64
	var statusAtual string
	err := tx.QueryRow("SELECT id, status FROM topicos WHERE area_id = ? AND nome = ?", areaID, nome).Scan(&id, &statusAtual)
	if err == nil {
		if status == "ativo" && statusAtual != "ativo" {
			return id, AtivarTopico(tx, id)
		}
		return id, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	var iniciado any
	if status == "ativo" {
		iniciado = dia(hoje())
	}
	res, err := tx.Exec("INSERT INTO topicos (area_id, nome, descricao, status, iniciado_em) VALUES (?, ?, ?, ?, ?)",
		areaID, nome, descricao, status, iniciado)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// AtivarTopico tira o tópico da fila e marca o dia em que começou.
func AtivarTopico(tx *sql.Tx, id int64) error {
	_, err := tx.Exec("UPDATE topicos SET status = 'ativo', iniciado_em = COALESCE(iniciado_em, ?) WHERE id = ?", dia(hoje()), id)
	return err
}

// SalvarAula guarda o texto da mini-aula do tópico.
func SalvarAula(tx *sql.Tx, id int64, aula string) error {
	_, err := tx.Exec("UPDATE topicos SET aula = ? WHERE id = ?", aula, id)
	return err
}

// ExcluirTopico apaga o tópico; os cards e o histórico dele vão junto (ON DELETE CASCADE).
func ExcluirTopico(tx *sql.Tx, id int64) error {
	_, err := tx.Exec("DELETE FROM topicos WHERE id = ?", id)
	return err
}

// NomesAreas lista as áreas na ordem em que foram criadas.
func NomesAreas(tx *sql.Tx) ([]string, error) {
	linhas, err := tx.Query("SELECT nome FROM areas ORDER BY slot")
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	nomes := []string{}
	for linhas.Next() {
		var n string
		if err := linhas.Scan(&n); err != nil {
			return nil, err
		}
		nomes = append(nomes, n)
	}
	return nomes, linhas.Err()
}

// TopicoResumido é o que a IA precisa saber de cada tópico.
type TopicoResumido struct {
	ID     int64
	Nome   string
	Nivel  int
	Status string
	Area   string
}

func TopicosResumidos(tx *sql.Tx) ([]TopicoResumido, error) {
	linhas, err := tx.Query(`SELECT t.id, t.nome, t.nivel, t.status, a.nome FROM topicos t
		JOIN areas a ON a.id = t.area_id ORDER BY a.slot, t.id`)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	lista := []TopicoResumido{}
	for linhas.Next() {
		var t TopicoResumido
		if err := linhas.Scan(&t.ID, &t.Nome, &t.Nivel, &t.Status, &t.Area); err != nil {
			return nil, err
		}
		lista = append(lista, t)
	}
	return lista, linhas.Err()
}

// TopicosSemAula são os tópicos de trilha (com descrição) e não pausados que ainda não ganharam
// aula, porque o preparo falhou ou foi interrompido.
func TopicosSemAula(tx *sql.Tx) ([]int64, error) {
	linhas, err := tx.Query(`SELECT id FROM topicos
		WHERE COALESCE(aula, '') = '' AND COALESCE(descricao, '') <> '' AND status <> 'pausado' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer linhas.Close()
	var ids []int64
	for linhas.Next() {
		var id int64
		if err := linhas.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, linhas.Err()
}

// DadosParaAula devolve o que a IA precisa para escrever a aula de um tópico que já existe.
func DadosParaAula(tx *sql.Tx, id int64) (nome, descricao, area string, err error) {
	err = tx.QueryRow(`SELECT t.nome, COALESCE(t.descricao, ''), a.nome FROM topicos t
		JOIN areas a ON a.id = t.area_id WHERE t.id = ?`, id).Scan(&nome, &descricao, &area)
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNaoEncontrado
	}
	return
}

// Topico é a tela de aula: dados do tópico, a aula e quantos cards ele tem.
type Topico struct {
	ID         int64  `json:"id"`
	Nome       string `json:"nome"`
	Descricao  string `json:"descricao"`
	Status     string `json:"status"`
	Nivel      int    `json:"nivel"`
	Aula       string `json:"aula"`
	Area       string `json:"area"`
	AreaID     int64  `json:"area_id"`
	Slot       int    `json:"slot"`
	Icone      string `json:"icone"`
	Cards      int    `json:"cards"`
	CardsNovos int    `json:"cards_novos"`
	// PrimeiraAula: nenhum card do tópico foi estudado ainda.
	PrimeiraAula bool `json:"primeira_aula"`
	// Praticar: quantos cards o botão "Praticar" traz (no máximo CardsPorPratica).
	Praticar int `json:"praticar"`
}

func ObterTopico(tx *sql.Tx, id int64) (*Topico, error) {
	var t Topico
	err := tx.QueryRow(`
		SELECT t.id, t.nome, COALESCE(t.descricao, ''), t.status, t.nivel, COALESCE(t.aula, ''),
		       a.nome, t.area_id, a.slot, a.icone,
		       (SELECT COUNT(*) FROM cards WHERE topico_id = t.id),
		       (SELECT COALESCE(SUM(novo), 0) FROM cards WHERE topico_id = t.id)
		FROM topicos t JOIN areas a ON a.id = t.area_id WHERE t.id = ?`, id).
		Scan(&t.ID, &t.Nome, &t.Descricao, &t.Status, &t.Nivel, &t.Aula, &t.Area, &t.AreaID, &t.Slot, &t.Icone,
			&t.Cards, &t.CardsNovos)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNaoEncontrado
	}
	if err != nil {
		return nil, err
	}
	t.PrimeiraAula = t.Cards > 0 && t.CardsNovos == t.Cards
	t.Praticar = min(t.Cards, CardsPorPratica)
	return &t, nil
}
