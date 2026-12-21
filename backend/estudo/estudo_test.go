package estudo

import (
	"database/sql"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestAtualizarNivel(t *testing.T) {
	casos := []struct {
		nome       string
		janela     []bool
		nivel      int
		nivelCard  int
		acertou    bool
		querNivel  int
		querJanela int // tamanho da janela depois
	}{
		{"card abaixo do nível não conta", []bool{true, true, true}, 3, 2, true, 3, 3},
		{"quarto acerto sobe", []bool{true, true, true}, 1, 1, true, 2, 0},
		{"4 acertos em 5 sobe", []bool{true, false, true, true}, 2, 2, true, 3, 0},
		{"terceiro erro desce", []bool{false, true, false}, 3, 3, false, 2, 0},
		{"nível 5 não passa de 5", []bool{true, true, true}, 5, 5, true, 5, 4},
		{"nível 1 não desce", []bool{false, false}, 1, 1, false, 1, 3},
		// com 6 respostas seriam 4 acertos (subiria); nas 5 últimas são só 3, então fica
		{"janela guarda só as 5 últimas", []bool{true, false, true, false, true}, 2, 3, true, 2, 5},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			janela, nivel := atualizarNivel(slices.Clone(c.janela), c.nivel, c.nivelCard, c.acertou)
			if nivel != c.querNivel || len(janela) != c.querJanela {
				t.Errorf("nível %d e janela %v; queria nível %d e janela com %d", nivel, janela, c.querNivel, c.querJanela)
			}
		})
	}
}

// responder aplica as notas em sequência, avançando o relógio até cada volta do card, e devolve
// o estado final, o horário da última resposta, os minutos de cada resposta e o último vencimento.
func responder(estado string, ref time.Time, notas ...int) (string, time.Time, []int, time.Time) {
	var minutos []int
	var due time.Time
	for i, nota := range notas {
		var m int
		estado, due, m = revisarFSRS(estado, nota, ref, false, "")
		minutos = append(minutos, m)
		if i < len(notas)-1 {
			ref = due // a próxima resposta acontece quando o card volta
		}
	}
	return estado, ref, minutos, due
}

func TestAgendaComoAnki(t *testing.T) {
	agora := time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local)
	dias := func(de, ate time.Time) float64 { return ate.Sub(de).Hours() / 24 }
	novo := estadoFSRSNovo(agora)

	t.Run("botões de um card novo", func(t *testing.T) {
		p := previsoes(novo, agora, false, "")
		if p["1"] != "em 1 min" || p["2"] != "em 5 min" || p["3"] != "em 10 min" || p["4"] == "em 1 min" {
			t.Errorf("previsões de um card novo: %v", p)
		}
	})

	// O passo depois do Bom encurta com os erros do dia, e o card se forma no 2º Bom seguido.
	casos := []struct {
		nome    string
		notas   []int
		minutos []int
	}{
		{"Bom, Bom", []int{3, 3}, []int{10, 0}},
		{"Errei, Bom, Bom", []int{1, 3, 3}, []int{1, 5, 0}},
		{"Errei, Errei, Bom, Bom", []int{1, 1, 3, 3}, []int{1, 1, 3, 0}},
		{"Difícil repete o passo", []int{2, 3, 3}, []int{5, 10, 0}},
		{"Fácil forma na hora", []int{4}, []int{0}},
		{"limite do dia", []int{1, 1, 1, 1}, []int{1, 1, 1, 0}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			_, _, minutos, _ := responder(novo, agora, c.notas...)
			if !slices.Equal(minutos, c.minutos) {
				t.Errorf("minutos %v, queria %v", minutos, c.minutos)
			}
		})
	}

	t.Run("no limite, Errei vai para amanhã", func(t *testing.T) {
		_, ref, _, due := responder(novo, agora, 1, 1, 1, 1)
		if d := dias(ref, due); d < 1 {
			t.Errorf("4º erro do dia devia ir para outro dia: %.2f dias", d)
		}
	})

	// O histórico conta: acertar de primeira dá mais dias do que acertar depois de errar.
	t.Run("histórico conta", func(t *testing.T) {
		_, ref1, _, due1 := responder(novo, agora, 3, 3)
		_, ref2, _, due2 := responder(novo, agora, 1, 1, 3, 3)
		if dias(ref1, due1) <= dias(ref2, due2) {
			t.Errorf("sem erros: %.1f dias; com 2 erros: %.1f dias", dias(ref1, due1), dias(ref2, due2))
		}
		_, ref3, _, due3 := responder(novo, agora, 4)
		if dias(ref3, due3) <= dias(ref1, due1) {
			t.Errorf("Fácil de primeira (%.1f dias) devia passar de Bom, Bom (%.1f dias)", dias(ref3, due3), dias(ref1, due1))
		}
	})

	// Card antigo errado: volta em 5 min, se forma no 1º Bom e cresce mais devagar que antes.
	t.Run("card antigo errado", func(t *testing.T) {
		estado, _, _, due := responder(novo, agora, 3, 3, 3) // já está em dias; volta em "due"
		_, _, _, dueSemErro := responder(estado, due, 3)
		estado, ref2, minutos, due2 := responder(estado, due, 1, 3)
		if !slices.Equal(minutos, []int{PassoErroAntigo, 0}) {
			t.Errorf("minutos depois do erro: %v", minutos)
		}
		if lerEstadoFSRS(estado).Lapses != 1 {
			t.Errorf("o erro devia contar como lapso: %+v", lerEstadoFSRS(estado).Card)
		}
		if dias(ref2, due2) >= dias(due, dueSemErro) {
			t.Errorf("depois do erro: %.1f dias; sem o erro seria %.1f", dias(ref2, due2), dias(due, dueSemErro))
		}
	})

	t.Run("dia novo zera as contas", func(t *testing.T) {
		estado, ref, _, _ := responder(novo, agora, 1) // errou hoje, ficou em aprendizagem
		amanha := ref.Add(24 * time.Hour)
		if p := previsoes(estado, amanha, false, ""); p["3"] != "em 10 min" {
			t.Errorf("no dia seguinte o Bom volta ao passo cheio: %v", p)
		}
	})

	// Formato antigo (só o fsrs.Card, com "Confirmar") continua sendo lido.
	velho := `{"Due":"2026-12-03T09:00:00Z","Stability":3,"Difficulty":5,"State":2,"Reps":2,"LastReview":"2026-12-01T09:00:00Z","Confirmar":1}`
	if e := lerEstadoFSRS(velho); e.State != 2 || e.Stability != 3 {
		t.Errorf("leitura do formato antigo: %+v", e)
	}
	if _, _, m := revisarFSRS(velho, 1, agora, false, ""); m != PassoErroAntigo {
		t.Errorf("card antigo errado devia voltar em %d min: %d", PassoErroAntigo, m)
	}
}

func TestIntervaloTexto(t *testing.T) {
	ref := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	casos := []struct {
		depois time.Duration
		quer   string
	}{
		{-time.Hour, "em 1 min"}, // já venceu: nunca mostra "em 0 min"
		{20 * time.Second, "em 1 min"},
		{10 * time.Minute, "em 10 min"},
		{3 * time.Hour, "em 3 h"},
		{24 * time.Hour, "amanhã"},
		{8 * 24 * time.Hour, "em 8 dias"},
		{90 * 24 * time.Hour, "em 3 meses"},
		{800 * 24 * time.Hour, "em 2 anos"},
	}
	for _, c := range casos {
		if got := intervaloTexto(ref.Add(c.depois), ref); got != c.quer {
			t.Errorf("intervaloTexto(+%v) = %q, queria %q", c.depois, got, c.quer)
		}
	}
}

func TestCardLimpo(t *testing.T) {
	casos := []struct {
		nome   string
		entra  CardNovo
		serve  bool
		tipo   string
		nivel  int
		opcoes int
	}{
		{"sem pergunta é descartado", CardNovo{Tipo: "flash", Pergunta: "  ", Resposta: "r"}, false, "", 0, 0},
		{"tipo desconhecido vira flash", CardNovo{Tipo: "quiz", Pergunta: "p", Resposta: "r", Nivel: 2}, true, "flash", 2, 0},
		{"múltipla com 1 opção vira flash", CardNovo{Tipo: "multipla", Pergunta: "p", Resposta: "r", Opcoes: []string{"a"}, Correta: 0, Nivel: 1}, true, "flash", 1, 0},
		{"múltipla com correta fora do intervalo vira flash", CardNovo{Tipo: "multipla", Pergunta: "p", Resposta: "r", Opcoes: []string{"a", "b"}, Correta: 2, Nivel: 1}, true, "flash", 1, 0},
		{"múltipla boa fica", CardNovo{Tipo: "multipla", Pergunta: "p", Resposta: "r", Opcoes: []string{"a", "b", "c", "d"}, Correta: 1, Nivel: 1}, true, "multipla", 1, 4},
		{"alternativa certa vazia vira flash", CardNovo{Tipo: "multipla", Pergunta: "p", Resposta: "r", Opcoes: []string{"a", " ", "b"}, Correta: 1, Nivel: 1}, true, "flash", 1, 0},
		{"mais de 4 alternativas vira flash", CardNovo{Tipo: "multipla", Pergunta: "p", Resposta: "r", Opcoes: []string{"a", "b", "c", "d", "e"}, Correta: 0, Nivel: 1}, true, "flash", 1, 0},
		{"nível 0 usa o padrão", CardNovo{Tipo: "aberta", Pergunta: "p", Resposta: "r"}, true, "aberta", 3, 0},
		{"nível acima de 5 vira 5", CardNovo{Tipo: "aberta", Pergunta: "p", Resposta: "r", Nivel: 9}, true, "aberta", 5, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			saida, serve := c.entra.Limpo(3)
			if serve != c.serve {
				t.Fatalf("serve = %v, queria %v", serve, c.serve)
			}
			if !serve {
				return
			}
			if saida.Tipo != c.tipo || saida.Nivel != c.nivel || len(saida.Opcoes) != c.opcoes {
				t.Errorf("veio %+v", saida)
			}
			if c.nome == "múltipla boa fica" && saida.Correta != 1 {
				t.Errorf("correta mudou: %+v", saida)
			}
			if saida.Tipo != "multipla" && saida.Correta != -1 {
				t.Errorf("fora da múltipla, correta devia ser -1: %+v", saida)
			}
		})
	}
}

func TestIntercalar(t *testing.T) {
	cards := func(ids ...int64) []Card {
		var lista []Card
		for _, id := range ids {
			lista = append(lista, Card{ID: id})
		}
		return lista
	}
	fila := intercalar(cards(1, 2, 3, 4, 5, 6, 7), cards(100, 200, 300), 3)
	var ids []int64
	for _, c := range fila {
		ids = append(ids, c.ID)
	}
	quer := []int64{1, 2, 3, 100, 4, 5, 6, 200, 7, 300}
	if !slices.Equal(ids, quer) {
		t.Errorf("ordem %v, queria %v", ids, quer)
	}
}

func TestIntervaloDesafio(t *testing.T) {
	casos := map[float64]int{0: 1, 0.5: 1, 0.6: 3, 0.8: 3, 0.85: 7, 1: 7}
	for taxa, quer := range casos {
		if got := intervaloDesafio(taxa); got != quer {
			t.Errorf("taxa %.2f: %d dias, queria %d", taxa, got, quer)
		}
	}
}

// A agenda das perguntas novas segue o desempenho: quem acerta tudo espera 7 dias, quem erra
// muito ganha no dia seguinte. Pedir mais ignora a agenda, mas não a regra do "já praticado hoje".
func TestAgendaDesafios(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "agenda.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	defer FixarRelogio(func() time.Time { return time.Date(2026, 12, 10, 12, 0, 0, 0, time.Local) })()
	anteontem := dia(hoje().AddDate(0, 0, -2))

	err = b.Transacao(func(tx *sql.Tx) error {
		// tópico 1 acerta tudo; tópico 2 erra quase tudo. Os dois ganharam pergunta anteontem.
		_, err := tx.Exec(`INSERT INTO areas (id, nome, slot) VALUES (1, 'Redes', 0);
			INSERT INTO topicos (id, area_id, nome, status, ultimo_desafio) VALUES
			  (1, 1, 'Forte', 'ativo', ?), (2, 1, 'Fraco', 'ativo', ?), (3, 1, 'Hoje', 'ativo', NULL)`, anteontem, anteontem)
		if err != nil {
			return err
		}
		for i := range 5 {
			_, err := tx.Exec(`INSERT INTO revisoes (topico_id, nota, nivel, revisado_em, dia) VALUES
				(1, 3, 1, 'x', ?), (2, ?, 1, 'x', ?), (3, 3, 1, 'x', ?)`,
				anteontem, map[bool]int{true: 3, false: 1}[i == 0], anteontem, dia(hoje()))
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	nomes := func(extra bool) (lista []string) {
		_ = b.Transacao(func(tx *sql.Tx) error {
			ts, err := TopicosParaDesafio(tx, 10, extra)
			for _, t := range ts {
				lista = append(lista, t.Nome)
			}
			return err
		})
		return lista
	}
	if got := nomes(false); !slices.Equal(got, []string{"Fraco"}) {
		t.Errorf("automático: %v (o forte espera 7 dias; o praticado hoje fica para amanhã)", got)
	}
	if got := nomes(true); !slices.Equal(got, []string{"Fraco", "Forte"}) {
		t.Errorf("pedido extra: %v (o mais fraco primeiro)", got)
	}
}

func TestCardLimpoReapontaCorreta(t *testing.T) {
	c, _ := CardNovo{Tipo: "multipla", Pergunta: "p", Resposta: "r", Opcoes: []string{"", "TCP", "UDP", "ICMP"}, Correta: 2, Nivel: 1}.Limpo(1)
	if c.Tipo != "multipla" || c.Opcoes[c.Correta] != "UDP" {
		t.Errorf("a certa era UDP; veio %+v", c)
	}
}
