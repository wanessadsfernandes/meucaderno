package estudo

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"time"

	fsrs "github.com/open-spaced-repetition/go-fsrs/v3"
)

func TestLimitarAteEntrevista(t *testing.T) {
	ref := time.Date(2026, 12, 21, 12, 0, 0, 0, time.Local)
	emDias := func(n int) string { return dia(ref.AddDate(0, 0, n)) }
	casos := []struct {
		nome       string
		entrevista string
		agendado   uint64
		quer       uint64
	}{
		{"sem preparação não muda", "", 30, 30},
		{"18 dias: no máximo 9", emDias(18), 30, 9},
		{"intervalo já curto fica", emDias(18), 4, 4},
		{"amanhã: 1 dia", emDias(1), 10, 1},
		{"no dia da entrevista não muda", emDias(0), 10, 10},
		{"depois da entrevista não muda", emDias(-3), 10, 10},
		{"fase de minutos não muda", emDias(18), 0, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			e := estadoCard{Card: fsrs.Card{ScheduledDays: c.agendado, Due: ref.Add(time.Duration(c.agendado) * 24 * time.Hour)}}
			novo := limitarAteEntrevista(e, ref, c.entrevista)
			if novo.ScheduledDays != c.quer || !novo.Due.Equal(ref.Add(time.Duration(c.quer)*24*time.Hour)) {
				t.Errorf("agendado %d (vence %v); queria %d", novo.ScheduledDays, novo.Due, c.quer)
			}
		})
	}
}

// Um tópico que já estudo entra na preparação com cards que só voltariam depois da entrevista.
func TestIncluirAntecipaRevisoes(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "antecipar.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	relogio := time.Date(2026, 12, 21, 12, 0, 0, 0, time.Local)
	defer FixarRelogio(func() time.Time { return relogio })()

	err = b.Transacao(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO areas (id, nome, slot) VALUES (1, 'IA', 0);
			INSERT INTO topicos (id, area_id, nome, status) VALUES (1, 1, 'RAG', 'ativo')`); err != nil {
			return err
		}
		longe, perto := relogio.AddDate(0, 0, 60), relogio.AddDate(0, 0, 2)
		for _, due := range []time.Time{longe, perto} {
			id, err := InserirCard(tx, 1, CardNovo{Tipo: "flash", Pergunta: "p", Resposta: "r", Nivel: 1}, "aula", time.Time{})
			if err != nil {
				return err
			}
			e := lerEstadoFSRS(estadoFSRSNovo(due))
			if _, err := tx.Exec("UPDATE cards SET novo = 0, due = ?, fsrs = ? WHERE id = ?", instante(due), gravarEstado(e), id); err != nil {
				return err
			}
		}
		prep, err := CriarPreparacao(tx, DadosVaga{Vaga: "IA", DataEntrevista: dia(relogio.AddDate(0, 0, 10))})
		if err != nil {
			return err
		}
		if err := IncluirNaPreparacao(tx, prep, []int64{1}); err != nil {
			return err
		}
		var dues [2]string
		var estado string
		if err := tx.QueryRow("SELECT due, fsrs FROM cards WHERE id = 1").Scan(&dues[0], &estado); err != nil {
			return err
		}
		if err := tx.QueryRow("SELECT due FROM cards WHERE id = 2").Scan(&dues[1]); err != nil {
			return err
		}
		teto := relogio.AddDate(0, 0, 5) // metade dos 10 dias que faltam
		if dues[0] != instante(teto) || !lerEstadoFSRS(estado).Due.Equal(teto) {
			t.Errorf("card de 60 dias vence em %s (fsrs %v); queria %v", dues[0], lerEstadoFSRS(estado).Due, teto)
		}
		if dues[1] != instante(perto) {
			t.Errorf("card que já vencia antes mudou: %s", dues[1])
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestEditarPreparacao(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "editar.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	relogio := time.Date(2026, 12, 21, 12, 0, 0, 0, time.Local)
	defer FixarRelogio(func() time.Time { return relogio })()

	err = b.Transacao(func(tx *sql.Tx) error {
		if err := EditarPreparacao(tx, DadosVaga{Vaga: "IA", DataEntrevista: dia(relogio)}); !errors.Is(err, ErrNaoEncontrado) {
			t.Errorf("sem preparação ativa: %v", err)
		}
		if _, err := tx.Exec(`INSERT INTO areas (id, nome, slot) VALUES (1, 'IA', 0);
			INSERT INTO topicos (id, area_id, nome, status) VALUES (1, 1, 'RAG', 'ativo')`); err != nil {
			return err
		}
		id, err := InserirCard(tx, 1, CardNovo{Tipo: "flash", Pergunta: "p", Resposta: "r", Nivel: 1}, "aula", time.Time{})
		if err != nil {
			return err
		}
		emNove := relogio.AddDate(0, 0, 9)
		if _, err := tx.Exec("UPDATE cards SET novo = 0, due = ?, fsrs = ? WHERE id = ?", instante(emNove), estadoFSRSNovo(emNove), id); err != nil {
			return err
		}
		prep, err := CriarPreparacao(tx, DadosVaga{Vaga: "IA", DataEntrevista: dia(relogio.AddDate(0, 0, 20))})
		if err != nil {
			return err
		}
		if err := IncluirNaPreparacao(tx, prep, []int64{1}); err != nil { // teto de 10 dias: o card fica
			return err
		}

		// Para mais longe: nada muda nos cards.
		if err := EditarPreparacao(tx, DadosVaga{Vaga: " Agentes ", Empresa: " MJV ", DataEntrevista: dia(relogio.AddDate(0, 0, 30)), DescricaoVaga: " LLMs "}); err != nil {
			return err
		}
		var due string
		tx.QueryRow("SELECT due FROM cards WHERE id = ?", id).Scan(&due)
		if due != instante(emNove) {
			t.Errorf("data mais longe mexeu no card: %s", due)
		}
		p, err := PreparacaoAtiva(tx)
		if err != nil {
			return err
		}
		if p.Vaga != "Agentes" || p.Empresa != "MJV" || p.DescricaoVaga != "LLMs" || p.Faltam != 30 {
			t.Errorf("dados editados: %+v", p)
		}

		// Para mais perto (6 dias, teto de 3): o card que venceria em 9 dias é antecipado.
		if err := EditarPreparacao(tx, DadosVaga{Vaga: "Agentes", DataEntrevista: dia(relogio.AddDate(0, 0, 6))}); err != nil {
			return err
		}
		tx.QueryRow("SELECT due FROM cards WHERE id = ?", id).Scan(&due)
		if due != instante(relogio.AddDate(0, 0, 3)) {
			t.Errorf("data mais perto: card vence em %s", due)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPreparacao(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "preparacao.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	relogio := time.Date(2026, 12, 21, 12, 0, 0, 0, time.Local)
	defer FixarRelogio(func() time.Time { return relogio })()

	// Tópico 1 (RAG) e 2 (Agentes) entram na preparação; o 3 (Inglês) fica fora.
	err = b.Transacao(func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO areas (id, nome, slot) VALUES (1, 'IA', 0), (2, 'Inglês', 1);
			INSERT INTO topicos (id, area_id, nome, status) VALUES (1, 1, 'RAG', 'ativo'), (2, 1, 'Agentes', 'ativo'), (3, 2, 'Verbos', 'ativo')`)
		if err != nil {
			return err
		}
		for topico := int64(1); topico <= 3; topico++ {
			cards := make([]CardNovo, 4)
			for i := range cards {
				cards[i] = CardNovo{Tipo: "flash", Pergunta: "p", Resposta: "r", Nivel: 1}
			}
			if topico == 3 {
				for _, c := range cards {
					if _, err := InserirCard(tx, topico, c, "aula", time.Time{}); err != nil {
						return err
					}
				}
				continue
			}
			if _, err := InserirPerguntas(tx, topico, cards); err != nil {
				return err
			}
		}
		id, err := CriarPreparacao(tx, DadosVaga{Vaga: "Engenharia de IA", DataEntrevista: dia(relogio.AddDate(0, 0, 4))})
		if err != nil {
			return err
		}
		if _, err := CriarPreparacao(tx, DadosVaga{Vaga: "Outra", DataEntrevista: dia(relogio)}); !errors.Is(err, ErrJaExiste) {
			t.Errorf("segunda preparação ativa: %v, queria ErrJaExiste", err)
		}
		return IncluirNaPreparacao(tx, id, []int64{1, 2, 2})
	})
	if err != nil {
		t.Fatal(err)
	}

	err = b.Transacao(func(tx *sql.Tx) error {
		// A revisão do dia não traz os cards novos da preparação, e eles não gastam o limite.
		dia, err := b.MontarSessao(tx, 0)
		if err != nil {
			return err
		}
		for _, c := range dia {
			if c.TopicoID != 3 {
				t.Errorf("card %d do tópico %d na revisão do dia", c.ID, c.TopicoID)
			}
		}

		painel, err := LerPainel(tx)
		if err != nil {
			return err
		}
		if painel.Faltam != 4 || len(painel.Assuntos) != 2 || painel.Perguntas != 8 || painel.Prontidao != 0 || painel.Delta != nil {
			t.Errorf("painel inicial: %+v", painel)
		}
		if len(painel.Agenda) != 4 || painel.Rodada.Novas != 8 {
			t.Errorf("agenda %v e rodada %+v", painel.Agenda, painel.Rodada)
		}

		rodada, comp, err := montarRodada(tx, painel.ID, false)
		if err != nil {
			return err
		}
		if comp.Novas != 8 || len(rodada) != 8 || rodada[0].TopicoID == rodada[1].TopicoID || !rodada[0].Entrevista {
			t.Errorf("rodada de 8 novas em rodízio: %+v", comp)
		}

		// Fácil num card novo daria dias; com a entrevista em 4 dias, volta em no máximo 2.
		res, err := Avaliar(tx, rodada[0].ID, Resposta{Nota: 4, Sessao: &Sessao{ID: "r1", Tipo: "preparacao"}})
		if err != nil {
			return err
		}
		if venc := lerEstadoFSRS(res.Card.estadoFSRS).Due; venc.After(relogio.Add(48 * time.Hour)) {
			t.Errorf("card da preparação vence em %v, depois do teto", venc)
		}
		if res.Card.Intervalos["4"] != "em 2 dias" {
			t.Errorf("previsão do Fácil com teto: %q", res.Card.Intervalos["4"])
		}

		if painel, err = LerPainel(tx); err != nil {
			return err
		}
		if painel.Vistas != 1 || painel.Prontidao != 50 {
			t.Errorf("depois de uma resposta: vistas %d, prontidão %d", painel.Vistas, painel.Prontidao)
		}

		// Encerrada, os cards novos voltam para a revisão do dia (dentro do limite).
		foto, _, err := FotoDaPreparacao(tx)
		if err != nil {
			return err
		}
		if err := EncerrarPreparacao(tx, painel.ID, foto); err != nil {
			return err
		}
		if dia, err = b.MontarSessao(tx, 0); err != nil {
			return err
		}
		if len(dia) != 11 { // 4 do Inglês + 7 novas (a respondida só vence daqui a 2 dias)
			t.Errorf("revisão do dia depois de encerrar: %d cards, queria 11", len(dia))
		}
		painel, err = LerPainel(tx)
		if painel != nil {
			t.Errorf("painel sem preparação ativa: %+v", painel)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestRodadaInteira(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "rodada.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	relogio := time.Date(2026, 12, 21, 12, 0, 0, 0, time.Local)
	defer FixarRelogio(func() time.Time { return relogio })()

	err = b.Transacao(func(tx *sql.Tx) error {
		_, err := tx.Exec(`INSERT INTO areas (id, nome, slot) VALUES (1, 'IA', 0);
			INSERT INTO topicos (id, area_id, nome, status) VALUES (1, 1, 'RAG', 'ativo'), (2, 1, 'Agentes', 'ativo')`)
		if err != nil {
			return err
		}
		for topico := int64(1); topico <= 2; topico++ {
			cards := make([]CardNovo, 4)
			for i := range cards {
				cards[i] = CardNovo{Tipo: "flash", Pergunta: "p", Resposta: "r", Nivel: 1}
			}
			if _, err := InserirPerguntas(tx, topico, cards); err != nil {
				return err
			}
		}
		prep, err := CriarPreparacao(tx, DadosVaga{Vaga: "IA", DataEntrevista: dia(relogio.AddDate(0, 0, 10))})
		if err != nil {
			return err
		}
		if err := IncluirNaPreparacao(tx, prep, []int64{1, 2}); err != nil {
			return err
		}
		responder := func(cards []Card) error {
			for _, c := range cards {
				if _, err := Avaliar(tx, c.ID, Resposta{Nota: 3}); err != nil {
					return err
				}
			}
			return nil
		}

		primeira, _, err := ProximaRodada(tx, prep, false)
		if err != nil {
			return err
		}
		if err := responder(primeira[:3]); err != nil {
			return err
		}
		if err := ExcluirCards(tx, []int64{primeira[3].ID}); err != nil {
			return err
		}
		// Pausada no meio: pedir de novo (até só os fracos) devolve o resto da mesma rodada, na ordem,
		// sem o card excluído.
		resto, comp, err := ProximaRodada(tx, prep, true)
		if err != nil {
			return err
		}
		if !slices.Equal(idsDos(resto), idsDos(primeira[4:])) || comp != (Composicao{Novas: 4, Total: 4}) {
			t.Errorf("resto da rodada: %v (%+v), queria %v", idsDos(resto), comp, idsDos(primeira[4:]))
		}
		painel, err := LerPainel(tx)
		if err != nil {
			return err
		}
		if painel.Rodadas != 0 || painel.RodadaAberta == nil || *painel.RodadaAberta != (RodadaAberta{Total: 8, Feitas: 4, Faltam: comp}) {
			t.Errorf("painel com a rodada aberta: rodadas %d, aberta %+v", painel.Rodadas, painel.RodadaAberta)
		}

		// Respondido o resto, a rodada termina e a próxima é outra.
		if err := responder(resto); err != nil {
			return err
		}
		if painel, err = LerPainel(tx); err != nil {
			return err
		}
		if painel.Rodadas != 1 || painel.RodadaAberta != nil || painel.Rodada.Total == 0 {
			t.Errorf("depois de terminar: rodadas %d, aberta %+v, próxima %+v", painel.Rodadas, painel.RodadaAberta, painel.Rodada)
		}
		relogio = relogio.Add(time.Minute)
		segunda, comp, err := ProximaRodada(tx, prep, false)
		if err != nil {
			return err
		}
		if len(segunda) == 0 || comp.Novas != 0 {
			t.Errorf("segunda rodada: %d cards (%+v)", len(segunda), comp)
		}
		if painel, err = LerPainel(tx); err != nil {
			return err
		}
		if painel.Rodadas != 1 || painel.RodadaAberta == nil || painel.RodadaAberta.Faltam.Total != len(segunda) {
			t.Errorf("com a segunda aberta: rodadas %d, aberta %+v", painel.Rodadas, painel.RodadaAberta)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTipoDaPergunta(t *testing.T) {
	var roteiro []string
	for n := 1; n <= 8; n++ {
		roteiro = append(roteiro, TipoDaPergunta(n))
	}
	quer := []string{PerguntaApresentacao, PerguntaTecnica, PerguntaComportamental, PerguntaTecnica,
		PerguntaTecnica, PerguntaComportamental, PerguntaTecnica, PerguntaTecnica}
	if !slices.Equal(roteiro, quer) {
		t.Errorf("roteiro de 8: %v", roteiro)
	}
}

func TestAssuntoComportamental(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "comportamental.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	err = b.Transacao(func(tx *sql.Tx) error {
		prep, err := CriarPreparacao(tx, DadosVaga{Vaga: "IA", DataEntrevista: dia(hoje().AddDate(0, 0, 5))})
		if err != nil {
			return err
		}
		id, err := AssuntoComportamental(tx, prep)
		if err != nil {
			return err
		}
		// Na segunda vez, o mesmo assunto: nada duplica.
		if outro, err := AssuntoComportamental(tx, prep); err != nil || outro != id {
			t.Errorf("segunda chamada: %d (%v), queria %d", outro, err, id)
		}
		assuntos, err := AssuntosDaPreparacao(tx, prep)
		if err != nil {
			return err
		}
		if len(assuntos) != 1 || assuntos[0].ID != id || assuntos[0].Area != "Carreira" || assuntos[0].Status != "ativo" {
			t.Errorf("assuntos da preparação: %+v", assuntos)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestPerguntasJaFeitas(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "jafeitas.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	err = b.Transacao(func(tx *sql.Tx) error {
		prep, err := CriarPreparacao(tx, DadosVaga{Vaga: "IA", DataEntrevista: dia(hoje().AddDate(0, 0, 5))})
		if err != nil {
			return err
		}
		primeiro, err := CriarSimulado(tx, prep, 5, "Me conta de você.")
		if err != nil {
			return err
		}
		falas := append(primeiro.Falas, Fala{Papel: "eu", Texto: "Sou a Wanessa.", Pergunta: 1},
			Fala{Papel: "entrevistadora", Texto: "Como funciona um RAG?", Pergunta: 2},
			Fala{Papel: "eu", Texto: "Busca e gera.", Pergunta: 2},
			Fala{Papel: "entrevistadora", Texto: "E o chunking?", Pergunta: 2, Aprofundamento: true},
			Fala{Papel: "eu", Texto: "Divide.", Pergunta: 2},
			Fala{Papel: "entrevistadora", Texto: "Obrigada!", Pergunta: 2, Fim: true})
		if err := SalvarFalas(tx, primeiro.ID, len(primeiro.Falas), falas); err != nil {
			return err
		}
		segundo, err := CriarSimulado(tx, prep, 5, "Fale sobre a sua trajetória.")
		if err != nil {
			return err
		}
		// Para o segundo, só a pergunta principal do primeiro: sem apresentação, seguimento nem encerramento.
		if feitas, err := PerguntasJaFeitas(tx, prep, segundo.ID); err != nil || !slices.Equal(feitas, []string{"Como funciona um RAG?"}) {
			t.Errorf("já feitas para o segundo: %v (%v)", feitas, err)
		}
		if feitas, err := PerguntasJaFeitas(tx, prep, primeiro.ID); err != nil || len(feitas) != 0 {
			t.Errorf("já feitas para o primeiro: %v (%v)", feitas, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSimuladoNoBanco(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "simulado.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	err = b.Transacao(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`INSERT INTO areas (id, nome, slot) VALUES (1, 'IA', 0);
			INSERT INTO topicos (id, area_id, nome, status) VALUES (1, 1, 'RAG', 'ativo'), (2, 1, 'Agentes', 'ativo')`); err != nil {
			return err
		}
		prep, err := CriarPreparacao(tx, DadosVaga{Vaga: "IA", DataEntrevista: dia(hoje())})
		if err != nil {
			return err
		}
		s, err := CriarSimulado(tx, prep, 5, "Primeira?")
		if err != nil {
			return err
		}
		if !s.Esperando() || s.PerguntaAtual() != 1 || s.Respondeu() || s.Terminou {
			t.Errorf("simulado novo: %+v", s)
		}
		lidas := len(s.Falas)
		s.Falas = append(s.Falas, Fala{Papel: "eu", Texto: "resposta", Pergunta: 1},
			Fala{Papel: "entrevistadora", Texto: "E se...?", Pergunta: 1, Aprofundamento: true},
			Fala{Papel: "eu", Texto: "seguimento", Pergunta: 1})
		if err := SalvarFalas(tx, s.ID, lidas, s.Falas); err != nil {
			return err
		}
		if err := SalvarFalas(tx, s.ID, lidas, s.Falas); !errors.Is(err, ErrInvalido) {
			t.Errorf("outra aba sobrescreveu a resposta: %v", err)
		}
		if s, err = ObterSimulado(tx, s.ID); err != nil {
			return err
		}
		if !s.Aprofundou() || !s.Respondeu() {
			t.Errorf("depois do seguimento: %+v", s)
		}
		f, err := EncerrarSimulado(tx, s, AvaliacaoGeral{Fortes: []string{"Exemplos concretos"}}, []RetornoResposta{
			{Pergunta: 1, Classe: "medio", TopicoID: 1, Nivel: 1, Cards: 2},
			{Pergunta: 2, Classe: "fraco", TopicoID: 2, Nivel: 1, Cards: 1},
			{Pergunta: 3, Classe: "forte"},              // sem assunto: fica fora da avaliação
			{Pergunta: 4, Classe: "médio", TopicoID: 1}, // classe desconhecida: para estudar, fora da avaliação
		})
		if err != nil {
			return err
		}
		if f.Boas != 2 || f.ParaEstudar != 2 || f.Cards != 3 || f.Minutos < 1 {
			t.Errorf("feedback: %+v", f)
		}
		if gravado, err := ObterSimulado(tx, s.ID); err != nil || !slices.Equal(gravado.Feedback.Geral.Fortes, []string{"Exemplos concretos"}) {
			t.Errorf("avaliação geral gravada: %v", err)
		}
		// Cada resposta com assunto virou uma revisão dele (média acerta, fraca erra) e entrou na janela do nível.
		var avaliacao string
		err = tx.QueryRow(`SELECT group_concat(topico_id || ':' || nota || ':' || COALESCE(resposta_usuario, '-') || ':' || sessao_id, ' ')
			FROM (SELECT * FROM revisoes ORDER BY id)`).Scan(&avaliacao)
		if err != nil {
			return err
		}
		quer := fmt.Sprintf("1:3:resposta\n\nseguimento:simulado-%d 2:1:-:simulado-%d", s.ID, s.ID)
		if avaliacao != quer {
			t.Errorf("revisões do simulado: %q, queria %q", avaliacao, quer)
		}
		var janelas string
		err = tx.QueryRow("SELECT group_concat(janela, ' ') FROM (SELECT janela FROM topicos ORDER BY id)").Scan(&janelas)
		if err != nil {
			return err
		}
		if janelas != "[true] [false]" {
			t.Errorf("janelas de nível: %s", janelas)
		}
		if err := SalvarFalas(tx, s.ID, len(s.Falas), s.Falas); !errors.Is(err, ErrInvalido) {
			t.Errorf("simulado encerrado aceitou falas: %v", err)
		}
		lista, aberto, err := SimuladosDaPreparacao(tx, prep)
		if err != nil {
			return err
		}
		if len(lista) != 1 || aberto != nil {
			t.Errorf("lista %+v, aberto %+v", lista, aberto)
		}
		// Sem nenhuma resposta de assunto, o simulado não deixa sessão vazia.
		outro, err := CriarSimulado(tx, prep, 5, "Outra?")
		if err != nil {
			return err
		}
		if _, err := EncerrarSimulado(tx, outro, AvaliacaoGeral{}, []RetornoResposta{{Pergunta: 1, Classe: "forte"}}); err != nil {
			return err
		}
		var sessoes int
		if err := tx.QueryRow("SELECT COUNT(*) FROM sessoes_estudo").Scan(&sessoes); err != nil {
			return err
		}
		if sessoes != 1 {
			t.Errorf("sessões: %d, queria só a do primeiro simulado", sessoes)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTipoDeSessaoEmBancoAntigo(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "antigo.db")
	antigo, err := sql.Open("sqlite", caminho)
	if err != nil {
		t.Fatal(err)
	}
	_, err = antigo.Exec(`CREATE TABLE sessoes_estudo (id TEXT PRIMARY KEY,
		tipo TEXT NOT NULL CHECK (tipo IN ('dia', 'topico', 'escolhida', 'extras')), iniciada_em TEXT NOT NULL);
		CREATE TABLE revisoes (id INTEGER PRIMARY KEY, card_id INTEGER, topico_id INTEGER NOT NULL, nota INTEGER NOT NULL,
		nivel INTEGER NOT NULL, resposta_usuario TEXT, revisado_em TEXT NOT NULL, dia TEXT NOT NULL,
		sessao_id TEXT REFERENCES sessoes_estudo(id) ON DELETE SET NULL, tempo_resposta_ms INTEGER);
		INSERT INTO sessoes_estudo VALUES ('s1', 'dia', 'x');
		INSERT INTO revisoes (topico_id, nota, nivel, revisado_em, dia, sessao_id) VALUES (1, 3, 1, 'x', '2026-12-01', 's1')`)
	antigo.Close()
	if err != nil {
		t.Fatal(err)
	}

	for range 2 { // a segunda abertura já encontra a tabela nova
		b, err := Abrir(caminho, 15)
		if err != nil {
			t.Fatal(err)
		}
		err = b.Transacao(func(tx *sql.Tx) error {
			var sessao string
			if err := tx.QueryRow("SELECT sessao_id FROM revisoes").Scan(&sessao); err != nil || sessao != "s1" {
				t.Errorf("revisão perdeu a sessão: %q, %v", sessao, err)
			}
			_, err := tx.Exec("INSERT OR IGNORE INTO sessoes_estudo VALUES ('s2', 'preparacao', 'x')")
			return err
		})
		b.Fechar()
		if err != nil {
			t.Fatalf("tipo novo de sessão: %v", err)
		}
	}
}
