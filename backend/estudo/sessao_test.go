package estudo

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestSessaoETempoDeResposta(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "sessao.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()

	var card int64
	err = b.Transacao(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO areas (id, nome, slot) VALUES (1, 'Redes', 0);
			INSERT INTO topicos (id, area_id, nome, status) VALUES (1, 1, 'TCP', 'ativo')`); err != nil {
			return err
		}
		card, err = InserirCard(tx, 1, CardNovo{Tipo: "flash", Pergunta: "p", Resposta: "r"}, "aula", time.Time{})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	err = b.Transacao(func(tx *sql.Tx) error {
		invalidas := []*Sessao{{ID: "s1", Tipo: "maratona"}, {Tipo: "dia"}, {ID: strings.Repeat("x", 65), Tipo: "dia"}}
		for _, s := range invalidas {
			if _, err := Avaliar(tx, card, Resposta{Nota: 3, Sessao: s}); !errors.Is(err, ErrInvalido) {
				t.Errorf("sessão %+v devia ser inválida: %v", s, err)
			}
		}
		// A sessão nasce na primeira resposta e as seguintes só apontam para ela; o tempo fora da
		// faixa (não medido ou pessoa longe) fica nulo.
		s1 := &Sessao{ID: "s1", Tipo: "dia"}
		respostas := []Resposta{
			{Nota: 3, Sessao: s1, TempoMs: 4200},
			{Nota: 3, Sessao: s1, TempoMs: TempoMaximoMs + 1},
			{Nota: 3},
		}
		for _, r := range respostas {
			if _, err := Avaliar(tx, card, r); err != nil {
				return err
			}
		}

		var sessoes int
		if err := tx.QueryRow("SELECT COUNT(*) FROM sessoes_estudo WHERE id = 's1' AND tipo = 'dia'").Scan(&sessoes); err != nil {
			return err
		}
		linhas, err := tx.Query("SELECT COALESCE(sessao_id, ''), COALESCE(tempo_resposta_ms, 0) FROM revisoes ORDER BY id")
		if err != nil {
			return err
		}
		defer linhas.Close()
		var gravadas []string
		for linhas.Next() {
			var s string
			var ms int
			if err := linhas.Scan(&s, &ms); err != nil {
				return err
			}
			gravadas = append(gravadas, fmt.Sprintf("%s/%d", s, ms))
		}
		if quer := []string{"s1/4200", "s1/0", "/0"}; sessoes != 1 || !slices.Equal(gravadas, quer) {
			t.Errorf("%d sessões e revisões %v; queria 1 sessão e %v", sessoes, gravadas, quer)
		}
		return linhas.Err()
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Um banco de antes das colunas novas ganha as colunas ao abrir, sem perder as revisões.
func TestColunasNovasEmBancoAntigo(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "antigo.db")
	antigo, err := sql.Open("sqlite", caminho)
	if err != nil {
		t.Fatal(err)
	}
	_, err = antigo.Exec(`CREATE TABLE revisoes (
		id INTEGER PRIMARY KEY, card_id INTEGER, topico_id INTEGER NOT NULL, nota INTEGER NOT NULL,
		nivel INTEGER NOT NULL, resposta_usuario TEXT, revisado_em TEXT NOT NULL, dia TEXT NOT NULL);
		INSERT INTO revisoes (topico_id, nota, nivel, revisado_em, dia) VALUES (1, 3, 1, 'x', '2026-12-01')`)
	antigo.Close()
	if err != nil {
		t.Fatal(err)
	}

	for range 2 { // abrir de novo não tenta criar a coluna outra vez
		b, err := Abrir(caminho, 15)
		if err != nil {
			t.Fatal(err)
		}
		var n int
		err = b.Transacao(func(tx *sql.Tx) error {
			return tx.QueryRow("SELECT COUNT(*) FROM revisoes WHERE sessao_id IS NULL AND tempo_resposta_ms IS NULL").Scan(&n)
		})
		b.Fechar()
		if err != nil || n != 1 {
			t.Fatalf("revisão antiga com as colunas novas: n=%d, %v", n, err)
		}
	}
}
