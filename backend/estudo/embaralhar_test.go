package estudo

import (
	"database/sql"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestAplicarOrdem(t *testing.T) {
	gravadas := []string{"a", "b", "c", "d"}
	casos := []struct {
		ordem   string
		opcoes  []string
		correta int
	}{
		{"[2,0,3,1]", []string{"c", "a", "d", "b"}, 3}, // a certa ("b") foi para a última posição
		{"", gravadas, 1},          // card antigo, sem ordem
		{"[0,0,1,2]", gravadas, 1}, // ordem inválida vale como a gravada
		{"[1,0]", gravadas, 1},     // tamanho diferente das alternativas
	}
	for _, caso := range casos {
		c := Card{Opcoes: slices.Clone(gravadas), Correta: 1}
		c.aplicarOrdem(caso.ordem)
		if !slices.Equal(c.Opcoes, caso.opcoes) || c.Correta != caso.correta || c.corretaOriginal != 1 {
			t.Errorf("ordem %q: %v certa %d; queria %v certa %d", caso.ordem, c.Opcoes, c.Correta, caso.opcoes, caso.correta)
		}
	}
}

// A cada resposta a certa muda de posição, e a conferência segue a posição da tela.
func TestCertaMudaDePosicao(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "embaralhar.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()

	var multipla, flash int64
	err = b.Transacao(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO areas (id, nome, slot) VALUES (1, 'Redes', 0);
			INSERT INTO topicos (id, area_id, nome, status) VALUES (1, 1, 'TCP', 'ativo')`); err != nil {
			return err
		}
		multipla, err = InserirCard(tx, 1, CardNovo{Tipo: "multipla", Pergunta: "p", Resposta: "SYN",
			Opcoes: []string{"ACK", "FIN", "SYN", "RST"}, Correta: 2}, "aula", time.Time{})
		if err != nil {
			return err
		}
		flash, err = InserirCard(tx, 1, CardNovo{Tipo: "flash", Pergunta: "p", Resposta: "r"}, "aula", time.Time{})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	err = b.Transacao(func(tx *sql.Tx) error {
		antes := -1
		for range 30 {
			c, err := ObterCard(tx, multipla)
			if err != nil {
				return err
			}
			if c.Opcoes[c.Correta] != "SYN" || !slices.Equal(slices.Sorted(slices.Values(c.Opcoes)), []string{"ACK", "FIN", "RST", "SYN"}) {
				t.Fatalf("alternativas embaralhadas erradas: %v, certa %d", c.Opcoes, c.Correta)
			}
			if c.Correta == antes {
				t.Fatalf("a certa ficou na mesma posição (%d) depois de responder", antes)
			}
			antes = c.Correta
			conf, err := Conferir(c, &c.Correta, false)
			if err != nil || !*conf.Certa {
				t.Fatalf("escolher a posição certa da tela devia acertar: %+v, %v", conf, err)
			}
			if _, err := Avaliar(tx, multipla, Resposta{Nota: 3}); err != nil {
				return err
			}
		}
		if _, err := Avaliar(tx, flash, Resposta{Nota: 3}); err != nil {
			return err
		}
		var ordem sql.NullString
		if err := tx.QueryRow("SELECT ordem FROM cards WHERE id = ?", flash).Scan(&ordem); err != nil {
			return err
		}
		if ordem.Valid {
			t.Errorf("card de virar não tem alternativas para embaralhar: %q", ordem.String)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
