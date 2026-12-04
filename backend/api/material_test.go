package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"meucaderno/backend/estudo"
)

// formulario manda um multipart/form-data, como o navegador faz ao enviar um arquivo.
func (c cliente) formulario(caminho string, campos map[string]string, nomeArquivo string, arquivo []byte) (int, []byte) {
	c.t.Helper()
	var corpo bytes.Buffer
	m := multipart.NewWriter(&corpo)
	for k, v := range campos {
		m.WriteField(k, v)
	}
	if nomeArquivo != "" {
		parte, _ := m.CreateFormFile("arquivo", nomeArquivo)
		parte.Write(arquivo)
	}
	m.Close()
	req := httptest.NewRequest("POST", caminho, &corpo)
	req.Header.Set("Content-Type", m.FormDataContentType())
	rec := httptest.NewRecorder()
	c.handler.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

// cardsMaterial é a resposta de /api/material/gerar.
type cardsMaterial struct {
	Area     string        `json:"area"`
	Topico   string        `json:"topico"`
	TopicoID int64         `json:"topico_id"`
	Cards    []estudo.Card `json:"cards"`
}

func TestMaterial(t *testing.T) {
	c := novoCliente(t)
	texto := "Permissões no Linux: r = 4, w = 2, x = 1. chmod 755 deixa o dono escrever."
	opcoes := func(extra map[string]string) map[string]string {
		campos := map[string]string{"texto": texto, "quantidade": "10", "nivel": "auto", "tipos": "flash,multipla", "quando": "hoje"}
		for k, v := range extra {
			campos[k] = v
		}
		return campos
	}
	sessaoHoje := func() []estudo.Card { return pedirOK[listaDeCards](c, "GET", "/api/sessao", nil).Cards }

	// Gerar já grava: os 10 cards entram na revisão de hoje (pela data, fora do limite de novos).
	status, b := c.formulario("/api/material/gerar", opcoes(nil), "", nil)
	if status != http.StatusOK {
		t.Fatalf("gerar: %d %s", status, b)
	}
	var gerado cardsMaterial
	json.Unmarshal(b, &gerado)
	if len(gerado.Cards) != 10 || gerado.Topico != "Permissões" || gerado.Cards[0].ID == 0 {
		t.Fatalf("gerado errado: %+v", gerado)
	}
	if n := len(sessaoHoje()); n != 10 {
		t.Fatalf("os cards gerados deviam estar na revisão de hoje; sessão tem %d", n)
	}

	// Tirar 2 da lista apaga do banco; devolver 1 grava de novo.
	c.status("POST", "/api/cards/excluir", map[string]any{"ids": []int64{gerado.Cards[0].ID, gerado.Cards[1].ID}}, http.StatusOK)
	devolvido := pedirOK[struct {
		Cards []estudo.Card `json:"cards"`
	}](c, "POST", "/api/material/salvar", map[string]any{
		"area": gerado.Area, "icone": "terminal", "topico": gerado.Topico, "quando": "hoje",
		"cards": []estudo.CardNovo{{Tipo: "flash", Pergunta: gerado.Cards[0].Pergunta, Resposta: gerado.Cards[0].Resposta}}})
	if len(devolvido.Cards) != 1 || devolvido.Cards[0].ID == 0 {
		t.Fatalf("devolver: %+v", devolvido)
	}
	if n := len(sessaoHoje()); n != 9 {
		t.Fatalf("depois de tirar 2 e devolver 1, a sessão devia ter 9; tem %d", n)
	}

	// Editar a pergunta e a resposta.
	editado := pedirOK[estudo.Card](c, "PATCH", fmt.Sprintf("/api/cards/%d", gerado.Cards[2].ID),
		map[string]string{"pergunta": "  O que faz o chmod -R? ", "resposta": "Aplica nas subpastas."})
	if editado.Pergunta != "O que faz o chmod -R?" || editado.Resposta != "Aplica nas subpastas." {
		t.Errorf("editar: %+v", editado)
	}
	c.status("PATCH", "/api/cards/999999", map[string]string{"pergunta": "x", "resposta": "y"}, http.StatusNotFound)
	c.status("PATCH", fmt.Sprintf("/api/cards/%d", gerado.Cards[2].ID), map[string]string{"pergunta": " ", "resposta": "y"}, http.StatusUnprocessableEntity)

	// Para amanhã: não entram hoje e aparecem na contagem de amanhã.
	if status, b := c.formulario("/api/material/gerar", opcoes(map[string]string{"quantidade": "5", "quando": "amanha"}), "", nil); status != http.StatusOK {
		t.Fatalf("gerar para amanhã: %d %s", status, b)
	}
	if n := len(sessaoHoje()); n != 9 {
		t.Fatalf("cards de amanhã entraram hoje: %d na sessão", n)
	}
	estado := pedirOK[estudo.Estado](c, "GET", "/api/estado", nil)
	if estado.Amanha.Chat != 5 {
		t.Errorf("amanhã devia ter 5 cards novos: %+v", estado.Amanha)
	}
	if len(estado.Topicos) != 1 || estado.Topicos[0].Status != "ativo" {
		t.Errorf("o material devia criar um tópico ativo só: %+v", estado.Topicos)
	}

	// "Já revisados" conta cards diferentes: errar e refazer o mesmo card conta uma vez.
	hojeCards := sessaoHoje()
	for _, nota := range []int{1, 3} {
		pedirOK[estudo.ResultadoAvaliacao](c, "POST", fmt.Sprintf("/api/cards/%d/avaliar", hojeCards[0].ID), map[string]int{"nota": nota})
	}
	pedirOK[estudo.ResultadoAvaliacao](c, "POST", fmt.Sprintf("/api/cards/%d/avaliar", hojeCards[1].ID), map[string]int{"nota": 4})
	if r := pedirOK[estudo.Estado](c, "GET", "/api/estado", nil).Resumo; r.Revisados != 2 {
		t.Errorf("revisados hoje: %d, queria 2 (%+v)", r.Revisados, r)
	}

	c.status("POST", "/api/material/salvar", map[string]any{"area": "Linux", "topico": "X", "quando": "ontem", "cards": gerado.Cards[:1]}, http.StatusUnprocessableEntity)
	c.status("POST", "/api/material/salvar", map[string]any{"area": "Linux", "topico": "X", "quando": "hoje", "cards": []any{}}, http.StatusUnprocessableEntity)
}

func TestMaterialPedidosInvalidos(t *testing.T) {
	c := novoCliente(t)
	opcoes := func(extra map[string]string) map[string]string {
		campos := map[string]string{"texto": "Permissões no Linux: r = 4, w = 2, x = 1.", "quantidade": "10", "nivel": "auto", "tipos": "flash", "quando": "hoje"}
		for k, v := range extra {
			campos[k] = v
		}
		return campos
	}
	invalidos := []struct {
		nome    string
		campos  map[string]string
		arquivo string
		dados   []byte
	}{
		{"sem material", opcoes(map[string]string{"texto": "curto"}), "", nil},
		{"quantidade", opcoes(map[string]string{"quantidade": "7"}), "", nil},
		{"nível", opcoes(map[string]string{"nivel": "9"}), "", nil},
		{"sem tipo", opcoes(map[string]string{"tipos": "nenhum"}), "", nil},
		{"quando", opcoes(map[string]string{"quando": "ontem"}), "", nil},
		{"formato", opcoes(nil), "planilha.xlsx", []byte{0x50, 0x4B, 0x03, 0x04, 0x14, 0x00}}, // assinatura de zip
	}
	for _, caso := range invalidos {
		if status, b := c.formulario("/api/material/gerar", caso.campos, caso.arquivo, caso.dados); status != http.StatusUnprocessableEntity {
			t.Errorf("%s: status %d, queria 422: %s", caso.nome, status, b)
		}
	}
	// Um .md vira texto (dá para mandar sem colar nada); um PDF é aceito pela assinatura.
	for nome, dados := range map[string][]byte{"notas.md": []byte("# Permissões\nchmod 644 arquivo.txt tira a execução."), "apostila.pdf": []byte("%PDF-1.4 conteúdo")} {
		if status, b := c.formulario("/api/material/gerar", opcoes(map[string]string{"texto": ""}), nome, dados); status != http.StatusOK {
			t.Errorf("%s: status %d: %s", nome, status, b)
		}
	}
	// A IA não achou nada no material: 422, e nada é gravado.
	if status, _ := c.formulario("/api/material/gerar", opcoes(map[string]string{"texto": "isto está vazio de conteúdo"}), "", nil); status != http.StatusUnprocessableEntity {
		t.Errorf("material sem cards: status %d, queria 422", status)
	}
}
