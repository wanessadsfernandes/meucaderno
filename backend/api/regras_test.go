package api

import (
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"meucaderno/backend/estudo"
)

// TestRegrasNoBackend confere que cada decisão que a tela mostra chega pronta no JSON.
func TestRegrasNoBackend(t *testing.T) {
	relogio := time.Date(2026, 12, 3, 9, 0, 0, 0, time.Local)
	t.Cleanup(estudo.FixarRelogio(func() time.Time { return relogio }))
	banco, err := estudo.Abrir(filepath.Join(t.TempDir(), "teste.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { banco.Fechar() })
	c := cliente{t, Novo(banco, iaFalsa{}, nil)}
	mudarNivel := func(nivel int) {
		err := banco.Transacao(func(tx *sql.Tx) error { _, err := tx.Exec("UPDATE topicos SET nivel = ?", nivel); return err })
		if err != nil {
			t.Fatal(err)
		}
	}

	// Aula nova: "Primeira aula" e quantos cards o "Praticar" traz.
	topico := pedirOK[estudo.Topico](c, "POST", "/api/aprender", map[string]string{"assunto": "Modelo OSI"})
	if !topico.PrimeiraAula || topico.Praticar != 5 {
		t.Errorf("tópico novo: primeira_aula %v, praticar %d", topico.PrimeiraAula, topico.Praticar)
	}

	// Estado: total, minutos, lista do tópico e se já há tópicos.
	estado := pedirOK[estudo.Estado](c, "GET", "/api/estado", nil)
	if !estado.TemTopicos || estado.Resumo.Total != 5 || estado.Resumo.Minutos != estudo.MinutosEstimados(5) || estado.Topicos[0].Lista != "estudando" {
		t.Errorf("estado: tem_topicos %v, resumo %+v, lista %q", estado.TemTopicos, estado.Resumo, estado.Topicos[0].Lista)
	}

	// Conferir: a alternativa certa, a errada, "não sei" e pedidos sem sentido.
	sessao := pedirOK[listaDeCards](c, "GET", "/api/sessao", nil).Cards
	var multipla, flash estudo.Card
	for _, card := range sessao {
		switch card.Tipo {
		case "multipla":
			multipla = card
		case "flash":
			flash = card
		}
	}
	certa := pedirOK[estudo.Conferencia](c, "POST", fmt.Sprintf("/api/cards/%d/conferir", multipla.ID), map[string]int{"escolha": multipla.Correta})
	if certa.Certa == nil || !*certa.Certa || certa.NotaSugerida != 3 {
		t.Errorf("alternativa certa: %+v", certa)
	}
	errada := pedirOK[estudo.Conferencia](c, "POST", fmt.Sprintf("/api/cards/%d/conferir", multipla.ID), map[string]int{"escolha": (multipla.Correta + 1) % 4})
	if errada.Certa == nil || *errada.Certa || *errada.Correta != multipla.Correta || errada.NotaSugerida != 1 {
		t.Errorf("alternativa errada: %+v", errada)
	}
	if naoSei := pedirOK[estudo.Conferencia](c, "POST", fmt.Sprintf("/api/cards/%d/conferir", flash.ID), map[string]bool{"nao_sei": true}); naoSei.NotaSugerida != 1 {
		t.Errorf("não sei: %+v", naoSei)
	}
	c.status("POST", fmt.Sprintf("/api/cards/%d/conferir", flash.ID), map[string]int{"escolha": 0}, 422)
	c.status("POST", fmt.Sprintf("/api/cards/%d/conferir", multipla.ID), map[string]int{"escolha": 9}, 422)
	c.status("POST", "/api/cards/99999/conferir", map[string]int{"escolha": 0}, 404)

	// Teoria: liberada no nível 1, fechada (403) no 3.
	if !flash.TeoriaLiberada {
		t.Error("no nível 1 a teoria devia estar liberada")
	}
	if teoria := pedirOK[estudo.Topico](c, "GET", fmt.Sprintf("/api/cards/%d/teoria", flash.ID), nil); teoria.Aula == "" {
		t.Errorf("teoria sem aula: %+v", teoria)
	}
	mudarNivel(3)
	if corpo := c.status("GET", fmt.Sprintf("/api/cards/%d/teoria", flash.ID), nil, 403); !strings.Contains(fmt.Sprint(corpo["detail"]), "nível 3") {
		t.Errorf("aviso da teoria fechada: %v", corpo)
	}
	if s := pedirOK[listaDeCards](c, "GET", "/api/sessao", nil).Cards; s[0].TeoriaLiberada {
		t.Error("no nível 3 a teoria devia estar fechada")
	}
	mudarNivel(4)
	if e := pedirOK[estudo.Estado](c, "GET", "/api/estado", nil); e.Topicos[0].Lista != "dominados" {
		t.Errorf("nível 4 devia ir para os dominados: %q", e.Topicos[0].Lista)
	}

	// Errei: o card volta depois de 1 card da fila.
	res := pedirOK[estudo.ResultadoAvaliacao](c, "POST", fmt.Sprintf("/api/cards/%d/avaliar", flash.ID), map[string]int{"nota": 1})
	if res.VoltaApos != 1 {
		t.Errorf("Errei devia voltar depois de 1 card: %d", res.VoltaApos)
	}

	// Trilha: os itens que você ainda não tem já vêm marcados (até 3).
	type trilha struct {
		Itens []itemSugerido `json:"itens"`
	}
	tr := pedirOK[trilha](c, "POST", "/api/trilhas/sugerir", map[string]string{"objetivo": "linux"})
	for _, it := range tr.Itens {
		if !it.Sugerido {
			t.Errorf("item novo devia vir marcado: %+v", it)
		}
	}

	// Desempenho: a regra de nível em texto.
	d := pedirOK[estudo.Desempenho](c, "GET", "/api/desempenho?dias=30", nil)
	if !strings.Contains(d.RegraNivel, "4 de 5") {
		t.Errorf("regra de nível: %q", d.RegraNivel)
	}

	// Conversa de hoje: não há; depois de perguntar, há; no dia seguinte, não há de novo.
	type atual struct {
		Conversa *estudo.Conversa `json:"conversa"`
	}
	if a := pedirOK[atual](c, "GET", "/api/conversas/atual", nil); a.Conversa != nil {
		t.Errorf("sem conversas, não devia haver conversa atual: %+v", a.Conversa)
	}
	conversaID, _, _ := perguntarNoChat(t, c, 0, "o que é TTL?")
	if a := pedirOK[atual](c, "GET", "/api/conversas/atual", nil); a.Conversa == nil || a.Conversa.ID != conversaID || len(a.Conversa.Mensagens) != 2 {
		t.Errorf("conversa de hoje: %+v", a.Conversa)
	}
	relogio = relogio.AddDate(0, 0, 1)
	if a := pedirOK[atual](c, "GET", "/api/conversas/atual", nil); a.Conversa != nil {
		t.Errorf("num dia novo o chat começa em branco: %+v", a.Conversa)
	}
}

// TestRecusaPedidoDeOutroSite: uma página de outro site não pode apagar nem criar nada no servidor local.
func TestRecusaPedidoDeOutroSite(t *testing.T) {
	banco, err := estudo.Abrir(filepath.Join(t.TempDir(), "teste.db"), 15)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { banco.Fechar() })
	h := Novo(banco, iaFalsa{}, nil)
	for _, site := range []string{"cross-site", "same-origin"} {
		req := httptest.NewRequest("POST", "/api/cards/excluir", strings.NewReader(`{"ids":[1]}`))
		req.Header.Set("Content-Type", "text/plain")
		req.Header.Set("Sec-Fetch-Site", site)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if barrado := rec.Code == http.StatusForbidden; barrado != (site == "cross-site") {
			t.Errorf("%s: status %d", site, rec.Code)
		}
	}
}
