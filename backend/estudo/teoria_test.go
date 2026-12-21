package estudo

import (
	"database/sql"
	"path/filepath"
	"testing"
	"time"
)

// Com a teoria aberta antes de responder, todo intervalo encolhe para FatorTeoria do normal.
func TestIntervaloComTeoria(t *testing.T) {
	agora := time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local)
	novo := estadoFSRSNovo(agora)
	if p := previsoes(novo, agora, true, ""); p["1"] != "em 1 min" || p["2"] != "em 4 min" || p["3"] != "em 8 min" {
		t.Errorf("minutos com a teoria (1 fica 1, 5 vira 4, 10 vira 8): %v", p)
	}

	emDias, ref, _, _ := responder(novo, agora, 3, 3, 3) // já está em dias
	_, dueNormal, _ := revisarFSRS(emDias, 3, ref, false, "")
	_, dueTeoria, _ := revisarFSRS(emDias, 3, ref, true, "")
	normal, teoria := dueNormal.Sub(ref).Hours()/24, dueTeoria.Sub(ref).Hours()/24
	if teoria != float64(encurtar(int(normal))) || teoria >= normal {
		t.Errorf("em dias: %.0f com a teoria, %.0f sem", teoria, normal)
	}
}

// A resposta com a teoria consultada fica registrada e não mexe no nível; com a teoria fechada
// no nível, a consulta não conta.
func TestRespostaComTeoria(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "teoria.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()

	err = b.Transacao(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO areas (id, nome, slot) VALUES (1, 'Redes', 0);
			INSERT INTO topicos (id, area_id, nome, status, nivel) VALUES (1, 1, 'Aberta', 'ativo', 1), (2, 1, 'Fechada', 'ativo', 3)`); err != nil {
			return err
		}
		novoCard := func(topico int64, nivel int) (int64, error) {
			return InserirCard(tx, topico, CardNovo{Tipo: "flash", Pergunta: "p", Resposta: "r", Nivel: nivel}, "aula", time.Time{})
		}

		// Cinco acertos com a teoria no nível 1: sem ela, quatro já subiriam o tópico.
		for range 5 {
			id, err := novoCard(1, 1)
			if err != nil {
				return err
			}
			res, err := Avaliar(tx, id, Resposta{Nota: 3, Teoria: true})
			if err != nil {
				return err
			}
			if res.Mudanca != nil {
				t.Fatalf("acerto com a teoria mexeu no nível: %+v", res.Mudanca)
			}
		}
		fechada, err := novoCard(2, 3)
		if err != nil {
			return err
		}
		if _, err := Avaliar(tx, fechada, Resposta{Nota: 3, Teoria: true}); err != nil {
			return err
		}

		var nivel, comTeoria, semTeoria int
		var janela string
		tx.QueryRow("SELECT nivel, janela FROM topicos WHERE id = 1").Scan(&nivel, &janela)
		tx.QueryRow("SELECT COUNT(*) FROM revisoes WHERE topico_id = 1 AND teoria_consultada = 1").Scan(&comTeoria)
		tx.QueryRow("SELECT COUNT(*) FROM revisoes WHERE topico_id = 2 AND teoria_consultada = 0").Scan(&semTeoria)
		if nivel != 1 || janela != "[]" || comTeoria != 5 || semTeoria != 1 {
			t.Errorf("nível %d, janela %s, %d com teoria no aberto, %d sem teoria no fechado", nivel, janela, comTeoria, semTeoria)
		}

		c, err := ObterCard(tx, fechada)
		if err != nil {
			return err
		}
		if c.IntervalosTeoria != nil {
			t.Errorf("com a teoria fechada não há intervalos de consulta: %v", c.IntervalosTeoria)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
