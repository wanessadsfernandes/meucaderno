package estudo

import (
	"testing"
	"time"
)

func TestRegras(t *testing.T) {
	t.Run("teoria até o nível 2", func(t *testing.T) {
		for nivel, quer := range map[int]bool{1: true, 2: true, 3: false, 5: false} {
			if TeoriaLiberada(nivel) != quer {
				t.Errorf("nível %d: liberada = %v", nivel, !quer)
			}
		}
	})

	t.Run("lista da barra lateral", func(t *testing.T) {
		casos := []struct {
			status string
			nivel  int
			quer   string
		}{
			{"ativo", 1, "estudando"}, {"ativo", 3, "estudando"}, {"ativo", 4, "dominados"},
			{"fila", 5, "estudando"}, {"pausado", 1, "oculto"},
		}
		for _, c := range casos {
			if got := ListaDoTopico(c.status, c.nivel); got != c.quer {
				t.Errorf("%s nível %d: %q, queria %q", c.status, c.nivel, got, c.quer)
			}
		}
	})

	t.Run("minutos estimados", func(t *testing.T) {
		for cards, quer := range map[int]int{0: 2, 1: 2, 10: 7, 40: 28} {
			if got := MinutosEstimados(cards); got != quer {
				t.Errorf("%d cards: %d min, queria %d", cards, got, quer)
			}
		}
	})

	t.Run("cards até voltar", func(t *testing.T) {
		for minutos, quer := range map[int]int{0: 0, 1: 1, 5: 5, 10: 10} {
			if got := CardsAteVoltar(minutos); got != quer {
				t.Errorf("%d min: %d cards, queria %d", minutos, got, quer)
			}
		}
	})

	t.Run("reforçar", func(t *testing.T) {
		baixo, alto := 50, 90
		if !PrecisaReforco(&baixo, "igual") || !PrecisaReforco(&alto, "desce") || PrecisaReforco(&alto, "sobe") || PrecisaReforco(nil, "igual") {
			t.Error("regra de reforço errada")
		}
	})

	t.Run("só a primeira resposta do dia conta para o nível", func(t *testing.T) {
		ref := time.Date(2026, 12, 4, 9, 0, 0, 0, time.Local)
		estado := estadoFSRSNovo(ref)
		if !primeiraRespostaDoDia(estado, ref) {
			t.Fatal("card novo: a primeira resposta devia contar")
		}
		estado, _, _ = revisarFSRS(estado, 1, ref, false, "")
		if primeiraRespostaDoDia(estado, ref.Add(time.Minute)) {
			t.Error("a repetição no mesmo dia não devia contar")
		}
		if !primeiraRespostaDoDia(estado, ref.AddDate(0, 0, 1)) {
			t.Error("no dia seguinte devia contar de novo")
		}
	})

	t.Run("conferir", func(t *testing.T) {
		multipla := &Card{Tipo: "multipla", Opcoes: []string{"a", "b", "c"}, Correta: 1}
		um, zero, fora := 1, 0, 3
		if c, err := Conferir(multipla, &um, false); err != nil || !*c.Certa || c.NotaSugerida != 3 {
			t.Errorf("alternativa certa: %+v %v", c, err)
		}
		if c, err := Conferir(multipla, &zero, false); err != nil || *c.Certa || *c.Correta != 1 || c.NotaSugerida != 1 {
			t.Errorf("alternativa errada: %+v %v", c, err)
		}
		if _, err := Conferir(multipla, &fora, false); err != ErrInvalido {
			t.Errorf("alternativa que não existe devia ser inválida: %v", err)
		}
		if _, err := Conferir(&Card{Tipo: "flash"}, &um, false); err != ErrInvalido {
			t.Errorf("card sem alternativas devia ser inválido: %v", err)
		}
		if c, err := Conferir(&Card{Tipo: "aberta"}, nil, true); err != nil || c.NotaSugerida != 1 || c.Certa != nil {
			t.Errorf("não sei: %+v %v", c, err)
		}
	})
}
