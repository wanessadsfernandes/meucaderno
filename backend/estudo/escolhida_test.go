package estudo

import (
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// TestRevisaoEscolhida: cada opção traz só cards já estudados dos tópicos marcados, até o teto,
// a prévia bate com o que é servido e a revisão do dia não muda.
func TestRevisaoEscolhida(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "escolhida.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	ref := time.Date(2026, 12, 10, 12, 0, 0, 0, time.Local)
	defer FixarRelogio(func() time.Time { return ref })()

	const ingles, dns, fila, pausado, soNovos, muitos = 1, 2, 3, 4, 5, 6
	var vencido, vencidoDepois, futuro, acertado, errado, erradoRecente, erradoMuito, novo, vencidoDNS int64
	err = b.Transacao(func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO areas (id, nome, slot) VALUES (1, 'Idiomas', 0), (2, 'Redes', 1);
			INSERT INTO topicos (id, area_id, nome, status) VALUES (1, 1, 'Inglês', 'ativo'), (2, 2, 'DNS', 'ativo'),
			  (3, 2, 'Na fila', 'fila'), (4, 2, 'Pausado', 'pausado'), (5, 1, 'Só novos', 'ativo'), (6, 2, 'Muitos', 'ativo')`)
		if err != nil {
			return err
		}
		card := func(topico int64, due time.Time, estudado bool) int64 {
			id, err := InserirCard(tx, topico, CardNovo{Tipo: "flash", Pergunta: "p", Resposta: "r", Nivel: 1}, "aula", due)
			if err == nil && estudado {
				_, err = tx.Exec("UPDATE cards SET novo = 0 WHERE id = ?", id)
			}
			if err != nil {
				t.Fatal(err)
			}
			return id
		}
		responder := func(id, topico int64, nota, diasAtras int) {
			quando := ref.AddDate(0, 0, -diasAtras)
			_, err := tx.Exec("INSERT INTO revisoes (card_id, topico_id, nota, nivel, revisado_em, dia) VALUES (?, ?, ?, 1, ?, ?)",
				id, topico, nota, instante(quando), dia(quando))
			if err != nil {
				t.Fatal(err)
			}
		}
		emDias := func(n int) time.Time { return ref.AddDate(0, 0, n) }

		vencido = card(ingles, ref.Add(-2*time.Hour), true)
		vencidoDepois = card(ingles, ref.Add(3*time.Hour), true) // ainda hoje
		futuro = card(ingles, emDias(10), true)
		acertado = card(ingles, emDias(3), true)
		responder(acertado, ingles, 3, 1)
		errado = card(ingles, emDias(5), true)
		responder(errado, ingles, 1, 3)
		erradoRecente = card(ingles, emDias(5), true)
		responder(erradoRecente, ingles, 2, 1) // Difícil também conta como erro
		erradoMuito = card(ingles, emDias(5), true)
		responder(erradoMuito, ingles, 2, 5)
		responder(erradoMuito, ingles, 1, 2)
		responder(erradoMuito, ingles, 1, 2) // mesmo dia: conta uma vez
		novo = card(ingles, time.Time{}, false)
		vencidoDNS = card(dns, ref.Add(-time.Hour), true)
		responder(vencidoDNS, dns, 1, 1)
		card(pausado, ref, true)
		card(soNovos, ref, false)
		for range MaxCardsEscolhidos + 10 {
			responder(card(muitos, ref, true), muitos, 1, 1)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	escolher := func(topicos []int64, quais string) ([]int64, error) {
		var ids []int64
		err := b.Transacao(func(tx *sql.Tx) error {
			cards, err := CardsEscolhidos(tx, topicos, quais)
			for _, c := range cards {
				if c.Novo {
					t.Errorf("%s: card novo %d entrou na revisão escolhida", quais, c.ID)
				}
				ids = append(ids, c.ID)
			}
			return err
		})
		return ids, err
	}
	sessaoDoDia := func() (ids []int64) {
		err := b.Transacao(func(tx *sql.Tx) error {
			cards, err := b.MontarSessao(tx, 0)
			for _, c := range cards {
				ids = append(ids, c.ID)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return ids
	}
	antes := sessaoDoDia()

	casos := []struct {
		nome     string
		topicos  []int64
		quais    string
		quer     []int64
		emOrdem  bool
		quantos  int // usado quando quer é nil
		proibido []int64
	}{
		{"hoje: vencidos até o fim do dia, por vencimento", []int64{ingles}, "hoje", []int64{vencido, vencidoDepois}, true, 0, []int64{novo, vencidoDNS}},
		{"hoje com dois tópicos", []int64{ingles, dns}, "hoje", []int64{vencido, vencidoDNS, vencidoDepois}, true, 0, []int64{novo}},
		{"erro: mais dias com erro e, no empate, o mais recente", []int64{ingles}, "erro", []int64{erradoMuito, erradoRecente, errado}, true, 0, []int64{acertado, novo}},
		{"todos: inclui os que vencem em outros dias", []int64{ingles}, "todos", []int64{vencido, vencidoDepois, futuro, acertado, errado, erradoRecente, erradoMuito}, false, 0, []int64{novo}},
		{"ids repetidos contam uma vez", []int64{ingles, ingles}, "hoje", []int64{vencido, vencidoDepois}, true, 0, nil},
		{"hoje respeita o teto", []int64{muitos}, "hoje", nil, false, MaxCardsEscolhidos, nil},
		{"erro respeita o teto", []int64{muitos}, "erro", nil, false, MaxCardsEscolhidos, nil},
		{"todos respeita o teto", []int64{muitos, ingles}, "todos", nil, false, MaxCardsEscolhidos, []int64{novo}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			ids, err := escolher(c.topicos, c.quais)
			if err != nil {
				t.Fatal(err)
			}
			switch {
			case c.quer == nil && len(ids) != c.quantos:
				t.Errorf("%d cards, queria %d", len(ids), c.quantos)
			case c.quer != nil && c.emOrdem && !slices.Equal(ids, c.quer):
				t.Errorf("cards %v, queria %v", ids, c.quer)
			case c.quer != nil && !c.emOrdem && !slices.Equal(slices.Sorted(slices.Values(ids)), slices.Sorted(slices.Values(c.quer))):
				t.Errorf("cards %v, queria %v (em qualquer ordem)", ids, c.quer)
			}
			for _, p := range c.proibido {
				if slices.Contains(ids, p) {
					t.Errorf("o card %d não devia entrar", p)
				}
			}
			var previa *Previa
			if err := b.Transacao(func(tx *sql.Tx) (err error) { previa, err = PreviaEscolhida(tx, c.topicos, c.quais); return err }); err != nil {
				t.Fatal(err)
			}
			if previa.Total != len(ids) || previa.Minutos != MinutosEstimados(len(ids)) {
				t.Errorf("prévia %+v, mas vieram %d cards", previa, len(ids))
			}
		})
	}

	t.Run("tópico que não pode ser escolhido", func(t *testing.T) {
		for _, topicos := range [][]int64{{99}, {fila}, {pausado}, {soNovos}, {ingles, 99}} {
			if _, err := escolher(topicos, "todos"); !errors.Is(err, ErrInvalido) {
				t.Errorf("tópicos %v: erro %v, queria ErrInvalido", topicos, err)
			}
		}
	})

	t.Run("estado diz quem dá para marcar", func(t *testing.T) {
		var e *Estado
		if err := b.Transacao(func(tx *sql.Tx) (err error) { e, err = b.LerEstado(tx); return err }); err != nil {
			t.Fatal(err)
		}
		quer := map[int64]bool{ingles: true, dns: true, fila: false, pausado: false, soNovos: false, muitos: true}
		for _, tp := range e.Topicos {
			if tp.Escolhivel != quer[tp.ID] {
				t.Errorf("%s: escolhivel = %v", tp.Nome, tp.Escolhivel)
			}
		}
	})

	t.Run("revisão do dia continua igual", func(t *testing.T) {
		if depois := sessaoDoDia(); !slices.Equal(antes, depois) {
			t.Errorf("a revisão do dia mudou: antes %v, depois %v", antes, depois)
		}
		if !slices.Contains(antes, novo) || !slices.Contains(antes, vencido) || slices.Contains(antes, futuro) {
			t.Errorf("a revisão do dia devia ter o card novo e o vencido, e não o futuro: %v", antes)
		}
	})
}
