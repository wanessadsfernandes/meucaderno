package estudo

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestAnaliseDaPreparacao(t *testing.T) {
	b, err := Abrir(filepath.Join(t.TempDir(), "analise.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Fechar()
	relogio := time.Date(2026, 12, 21, 12, 0, 0, 0, time.Local)
	defer FixarRelogio(func() time.Time { return relogio })()

	err = b.Transacao(func(tx *sql.Tx) error {
		// Uma preparação encerrada antes de haver análise e uma resposta de antes da preparação nova.
		_, err := tx.Exec(`INSERT INTO areas (id, nome, slot) VALUES (1, 'IA', 0);
			INSERT INTO topicos (id, area_id, nome, status) VALUES (1, 1, 'RAG', 'ativo'), (2, 1, 'Agentes', 'ativo');
			INSERT INTO preparacoes (vaga, data_entrevista, ativa, criada_em, encerrada_em) VALUES ('Antiga', '2026-11-12', 0, ?, ?);
			INSERT INTO revisoes (topico_id, nota, nivel, revisado_em, dia) VALUES (1, 1, 1, ?, '2026-12-01')`,
			instante(relogio.AddDate(0, -2, 0)), instante(relogio.AddDate(0, -1, 0)), instante(relogio.AddDate(0, 0, -20)))
		if err != nil {
			return err
		}
		antiga := int64(1)
		id, err := CriarPreparacao(tx, DadosVaga{Vaga: "Engenharia de IA", Empresa: "MJV", DataEntrevista: dia(relogio.AddDate(0, 0, 5))})
		if err != nil {
			return err
		}
		if err := IncluirNaPreparacao(tx, id, []int64{1, 2}); err != nil {
			return err
		}
		relogio = relogio.AddDate(0, 0, 2)

		// Um simulado encerrado (uma resposta média de RAG) e um ainda aberto, que fica de fora.
		s, err := CriarSimulado(tx, id, 5, "Primeira?")
		if err != nil {
			return err
		}
		geral := AvaliacaoGeral{Fortes: []string{"Exemplos concretos"}}
		if _, err := EncerrarSimulado(tx, s, geral, []RetornoResposta{{Pergunta: 2, Classe: "medio", TopicoID: 1, Topico: "RAG", Nivel: 1}}); err != nil {
			return err
		}
		if _, err := CriarSimulado(tx, id, 5, "Outra?"); err != nil {
			return err
		}

		foto, simulados, err := FotoDaPreparacao(tx)
		if err != nil {
			return err
		}
		// RAG: uma resposta errada antiga e a média do simulado (50%); Agentes sem treino conta zero.
		if foto.Dias != 3 || foto.Respostas != 1 || foto.Prontidao != 25 || foto.Empresa != "MJV" {
			t.Errorf("números: dias %d, respostas %d, prontidão %d, empresa %q", foto.Dias, foto.Respostas, foto.Prontidao, foto.Empresa)
		}
		if len(foto.Assuntos) != 2 || foto.Assuntos[1].Acerto != nil || *foto.Assuntos[0].Acerto != 50 {
			t.Errorf("assuntos: %+v", foto.Assuntos)
		}
		if len(foto.Simulados) != 1 || foto.Simulados[0].Boas != 1 || len(simulados) != 1 || simulados[0].Geral.Fortes[0] != "Exemplos concretos" {
			t.Errorf("simulados: %+v, feedbacks %+v", foto.Simulados, simulados)
		}

		foto.Sintese = SinteseAnalise{Resumo: "Quase lá.", Seguir: []PassoSeguir{{Assunto: "Agentes", OQue: "Treinar"}}}
		if err := EncerrarPreparacao(tx, id, foto); err != nil {
			return err
		}
		if atual, err := PreparacaoAtiva(tx); err != nil || atual != nil {
			t.Errorf("continua ativa: %+v, %v", atual, err)
		}
		if err := EncerrarPreparacao(tx, id, foto); !errors.Is(err, ErrNaoEncontrado) {
			t.Errorf("encerrou duas vezes: %v", err)
		}
		if _, _, err := FotoDaPreparacao(tx); !errors.Is(err, ErrNaoEncontrado) {
			t.Errorf("foto sem preparação ativa: %v", err)
		}

		lista, err := PreparacoesAnteriores(tx)
		if err != nil {
			return err
		}
		if len(lista) != 2 || lista[0].ID != id || lista[0].Prontidao == nil || *lista[0].Prontidao != 25 ||
			lista[1].ID != antiga || lista[1].Prontidao != nil {
			t.Errorf("anteriores: %+v", lista)
		}
		a, err := ObterAnalise(tx, id)
		if err != nil {
			return err
		}
		if a.Sintese.Resumo != "Quase lá." || a.EncerradaEm != instante(relogio) || a.Prontidao != 25 {
			t.Errorf("análise guardada: %+v", a)
		}
		if _, err := ObterAnalise(tx, antiga); !errors.Is(err, ErrNaoEncontrado) {
			t.Errorf("análise da antiga: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
