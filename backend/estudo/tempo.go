package estudo

import (
	"fmt"
	"math"
	"time"
)

// O banco guarda instantes em UTC com largura fixa (comparar textos = comparar datas) e dias no
// fuso local ("2026-12-03"), que é o "dia" de quem estuda.
const (
	formatoInstante = "2006-01-02T15:04:05.000Z07:00"
	formatoDia      = "2006-01-02"
)

var diasSemana = [...]string{"Dom", "Seg", "Ter", "Qua", "Qui", "Sex", "Sáb"}

// agora é variável para os testes poderem trocar o relógio.
var agora = func() time.Time { return time.Now().UTC() }

// FixarRelogio troca o relógio do pacote e devolve a função que desfaz a troca (para testes de
// outros pacotes).
func FixarRelogio(fn func() time.Time) (desfazer func()) {
	antes := agora
	agora = fn
	return func() { agora = antes }
}

// hoje devolve a meia-noite local do dia atual.
func hoje() time.Time { return inicioDoDia(agora()) }

func inicioDoDia(t time.Time) time.Time {
	a, m, d := t.In(time.Local).Date()
	return time.Date(a, m, d, 0, 0, 0, 0, time.Local)
}

// fimDoDia é a meia-noite do dia seguinte: um limite exclusivo (use "<", nunca "<=").
func fimDoDia(t time.Time) time.Time { return inicioDoDia(t).AddDate(0, 0, 1) }

func instante(t time.Time) string { return t.UTC().Format(formatoInstante) }

func lerInstante(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}
	}
	return t
}

func dia(t time.Time) string { return t.In(time.Local).Format(formatoDia) }

func lerDia(s string) time.Time {
	t, err := time.ParseInLocation(formatoDia, s, time.Local)
	if err != nil {
		return time.Time{}
	}
	return t
}

// diasEntre conta dias de calendário entre duas datas locais (arredonda por causa do horário de verão).
func diasEntre(de, ate time.Time) int {
	return int(math.Round(inicioDoDia(ate).Sub(inicioDoDia(de)).Hours() / 24))
}

// segunda devolve a segunda-feira da semana de t.
func segunda(t time.Time) time.Time {
	d := inicioDoDia(t)
	return d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7))
}

// intervaloTexto escreve "em 10 min", "amanhã", "em 8 dias"... para os botões de nota.
func intervaloTexto(due, ref time.Time) string {
	segundos := math.Max(0, due.Sub(ref).Seconds())
	if minutos := int(math.Round(segundos / 60)); minutos < 60 {
		return fmt.Sprintf("em %d min", max(1, minutos))
	}
	if horas := int(math.Round(segundos / 3600)); horas < 24 {
		return fmt.Sprintf("em %d h", horas)
	}
	dias := int(math.Round(segundos / 86400))
	switch {
	case dias == 1:
		return "amanhã"
	case dias < 60:
		return fmt.Sprintf("em %d dias", dias)
	case dias < 730:
		return fmt.Sprintf("em %d meses", int(math.Round(float64(dias)/30)))
	default:
		return fmt.Sprintf("em %d anos", int(math.Round(float64(dias)/365)))
	}
}

// rotuloDia: "Hoje", "Amanhã" ou o dia da semana abreviado.
func rotuloDia(d, ref time.Time) string {
	switch diasEntre(ref, d) {
	case 0:
		return "Hoje"
	case 1:
		return "Amanhã"
	}
	return diasSemana[d.Weekday()]
}
