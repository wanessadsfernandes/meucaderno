package ia

import (
	"cmp"
	"context"
	"fmt"
	"strings"

	"meucaderno/backend/estudo"
)

// MaxSimuladosNaAnalise limita quantos simulados (os mais recentes) a IA lê na análise.
const MaxSimuladosNaAnalise = 10

// PedidoAnalise é o que a IA lê para analisar a preparação inteira.
type PedidoAnalise struct {
	DescricaoVaga string
	Numeros       *estudo.AnalisePreparacao
	Simulados     []estudo.FeedbackSimulado // do primeiro ao último
}

func trechoAssuntos(assuntos []estudo.AssuntoAnalise) string {
	var b strings.Builder
	for _, a := range assuntos {
		if a.Acerto == nil {
			fmt.Fprintf(&b, "- %s (area %s, %d questions): not trained\n", a.Nome, a.Area, a.Perguntas)
		} else {
			fmt.Fprintf(&b, "- %s (area %s, %d questions): %d%%\n", a.Nome, a.Area, a.Perguntas, *a.Acerto)
		}
	}
	return cmp.Or(b.String(), "(none)\n")
}

// trechoSimulados resume cada simulado: a avaliação geral e o veredito de cada pergunta.
func trechoSimulados(simulados []estudo.FeedbackSimulado) string {
	if len(simulados) == 0 {
		return "(no mock interviews)\n"
	}
	inicio := max(0, len(simulados)-MaxSimuladosNaAnalise)
	var b strings.Builder
	for i := inicio; i < len(simulados); i++ {
		s := simulados[i]
		fmt.Fprintf(&b, "Mock interview %d: %d of %d answers good or strong.\n", i+1, s.Boas, len(s.Itens))
		if len(s.Geral.Fortes) > 0 {
			fmt.Fprintf(&b, "  Worked: %s\n", strings.Join(s.Geral.Fortes, "; "))
		}
		if len(s.Geral.Melhorar) > 0 {
			fmt.Fprintf(&b, "  To improve: %s\n", strings.Join(s.Geral.Melhorar, "; "))
		}
		for _, it := range s.Itens {
			tipo := tipoEmIngles[estudo.TipoDaPergunta(it.Pergunta)]
			if it.Topico != "" {
				tipo += ", " + it.Topico
			}
			fmt.Fprintf(&b, "  - Q%d (%s) %q: %s, %s", it.Pergunta, tipo, it.Enunciado, it.Classe, it.Veredito)
			if it.Faltou != "" {
				fmt.Fprintf(&b, ". Missing: %s", it.Faltou)
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}

// AnalisePreparacao escreve a análise geral da preparação a partir dos números e dos simulados.
func (c *Cliente) AnalisePreparacao(ctx context.Context, p PedidoAnalise) (*estudo.SinteseAnalise, error) {
	n := p.Numeros
	prompt := fmt.Sprintf(`The candidate has just finished preparing for a job interview at %s for the role: %s
%s
Preparation: %d days, %d answers to practice questions, %d rounds finished. Readiness at the end: %d%% (average accuracy over the last %d answers of each subject; an untrained subject counts as zero).

Accuracy per subject at the end:
%s
Mock interviews, oldest first:
%s
Write, in Portuguese, speaking to the candidate ("você"), a general analysis of the whole preparation:
- "resumo": 2 or 3 sentences on how ready they are for the interview and what weighs most now.
- "fortes": 2 or 3 strengths, backed by the numbers or by patterns that repeat across the mock interviews (such as progress from the first to the last).
- "melhorar": 2 or 3 concrete points that still need work, the most important first.
- "seguir": 1 to 3 subjects to keep studying, the weakest or most important for the role first: "assunto" is the exact subject name from the list above and "o_que" one concrete action, up to 20 words.
Base everything on the data above and never invent numbers. If there were no mock interviews, base it on the subjects.`,
		cmp.Or(n.Empresa, "a company"), n.Vaga, trechoVaga(p.DescricaoVaga), n.Dias, n.Respostas, n.Rodadas, n.Prontidao, estudo.JanelaDesempenho,
		trechoAssuntos(n.Assuntos), trechoSimulados(p.Simulados))
	s, err := gerarJSON[estudo.SinteseAnalise](ctx, c, prompt, c.modelo, "medium", 8000)
	if err != nil {
		return nil, err
	}
	s.Resumo = strings.TrimSpace(s.Resumo)
	if s.Resumo == "" {
		return nil, novoErro("A IA não escreveu a análise. Tente de novo.")
	}
	s.Fortes, s.Melhorar = pontos(s.Fortes), pontos(s.Melhorar)
	passos := []estudo.PassoSeguir{}
	for _, ps := range s.Seguir {
		ps.Assunto, ps.OQue = strings.TrimSpace(ps.Assunto), strings.TrimSpace(ps.OQue)
		if ps.Assunto != "" && ps.OQue != "" {
			passos = append(passos, ps)
		}
	}
	s.Seguir = passos[:min(len(passos), 3)]
	return s, nil
}
