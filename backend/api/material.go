package api

// Material de estudo: a pessoa cola um texto ou envia um arquivo e a IA cria cards só com o
// que está nele. Os cards vão direto para a revisão (gerarCardsMaterial); depois a pessoa
// pode tirar (POST /api/cards/excluir), devolver (salvarCardsMaterial) ou editar (PATCH /api/cards/{id}).

import (
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"meucaderno/backend/estudo"
	"meucaderno/backend/ia"
)

// Limites do material. A API do Claude aceita PDFs maiores, mas o pedido inteiro tem teto
// e o arquivo vai em base64 (fica 1/3 maior); imagens têm limite próprio de 5 MB.
const (
	maxPDF        = 20 << 20 // 20 MB
	maxImagem     = 5 << 20
	maxCorpo      = maxPDF + 1<<20 // o arquivo mais os outros campos do formulário
	maxTexto      = 150_000        // em caracteres
	minTexto      = 20
	maxCardsSalvo = 30
)

var quantidadesMaterial = []int{5, 10, 20, 30}

// gerarCardsMaterial recebe um formulário multipart com o material e as opções, pede os
// cards à IA e já os grava na revisão.
func (s *Servidor) gerarCardsMaterial(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxCorpo)
	if err := r.ParseMultipartForm(maxCorpo); err != nil {
		var grande *http.MaxBytesError
		if errors.As(err, &grande) {
			return invalido("O arquivo é grande demais. Envie um PDF de até 20 MB ou uma imagem de até 5 MB.")
		}
		return invalido("Pedido inválido: %v", err)
	}

	p, err := lerPedidoMaterial(r)
	if err != nil {
		return err
	}
	quando := r.FormValue("quando")
	if quando != "hoje" && quando != "amanha" {
		return invalido(`"quando" precisa ser "hoje" ou "amanha".`)
	}

	var areas []string
	var topicos []estudo.TopicoResumido
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		var err error
		if areas, err = estudo.NomesAreas(tx); err != nil {
			return err
		}
		topicos, err = estudo.TopicosResumidos(tx)
		return err
	})
	if err != nil {
		return err
	}

	res, err := s.ia.CardsDoMaterial(r.Context(), p, areas, topicos)
	if err != nil {
		return err
	}
	if len(res.Cards) == 0 {
		return falha(http.StatusUnprocessableEntity,
			"A IA não encontrou no material o bastante para criar cards. Confira se o texto ou o arquivo está legível.")
	}
	topicoID, cards, err := s.gravarCardsMaterial(res.Area, res.Icone, res.Topico, quando, res.Cards)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"area": res.Area, "icone": res.Icone, "topico": res.Topico,
		"topico_id": topicoID, "quando": quando, "cards": naoNulo(cards)})
}

// lerPedidoMaterial confere cada campo do formulário e monta o pedido para a IA.
func lerPedidoMaterial(r *http.Request) (ia.PedidoMaterial, error) {
	campo := func(nome string) string { return strings.TrimSpace(r.FormValue(nome)) }
	p := ia.PedidoMaterial{Texto: campo("texto"), Area: campo("area"), Topico: campo("topico"), Foco: campo("foco")}

	// arquivo (opcional)
	arquivo, cab, err := r.FormFile("arquivo")
	switch {
	case errors.Is(err, http.ErrMissingFile):
		// sem arquivo: o material é só o texto
	case err != nil:
		return p, invalido("Não consegui ler o arquivo: %v", err)
	default:
		defer arquivo.Close()
		dados, err := io.ReadAll(arquivo)
		if err != nil {
			return p, invalido("Não consegui ler o arquivo: %v", err)
		}
		if err := guardarArquivo(&p, cab.Filename, dados); err != nil {
			return p, err
		}
	}

	if n := utf8.RuneCountInString(p.Texto); n > maxTexto {
		return p, invalido("O texto é longo demais (%d caracteres). Mande até %d, ou divida em partes.", n, maxTexto)
	}
	if p.Arquivo == nil && utf8.RuneCountInString(p.Texto) < minTexto {
		return p, invalido("Cole um texto (pelo menos %d caracteres) ou envie um arquivo.", minTexto)
	}
	if err := tamanho("área", p.Area, 0, 60); err != nil {
		return p, err
	}
	if err := tamanho("tópico", p.Topico, 0, 100); err != nil {
		return p, err
	}
	if err := tamanho("foco", p.Foco, 0, 300); err != nil {
		return p, err
	}

	p.Quantidade, _ = strconv.Atoi(campo("quantidade"))
	if !slices.Contains(quantidadesMaterial, p.Quantidade) {
		return p, invalido("Quantidade inválida: escolha 5, 10, 20 ou 30 cards.")
	}
	if nivel := campo("nivel"); nivel != "" && nivel != "auto" {
		p.Nivel, err = strconv.Atoi(nivel)
		if err != nil || p.Nivel < 1 || p.Nivel > 5 {
			return p, invalido("Nível inválido: use automático ou de 1 a 5.")
		}
	}
	// "tipos" vem como "flash,multipla": guardamos só os que existem, na ordem de ia.TiposCard
	pedidos := strings.Split(campo("tipos"), ",")
	for _, t := range ia.TiposCard {
		if slices.Contains(pedidos, t) {
			p.Tipos = append(p.Tipos, t)
		}
	}
	if len(p.Tipos) == 0 {
		return p, invalido("Escolha ao menos um tipo de card.")
	}
	if evitar := campo("evitar"); evitar != "" {
		if err := json.Unmarshal([]byte(evitar), &p.Evitar); err != nil {
			return p, invalido("Lista de perguntas a evitar inválida.")
		}
	}
	return p, nil
}

// guardarArquivo decide o que fazer com o arquivo pelo conteúdo (e não só pela extensão,
// que pode mentir): PDF e imagem vão inteiros para a IA; texto e Markdown viram texto.
func guardarArquivo(p *ia.PedidoMaterial, nome string, dados []byte) error {
	tipo := http.DetectContentType(dados)
	ext := strings.ToLower(filepath.Ext(nome))
	switch {
	case tipo == "application/pdf":
		if len(dados) > maxPDF {
			return invalido("O PDF passa de 20 MB. Envie só as páginas que quer estudar.")
		}
		p.Arquivo, p.TipoArquivo = dados, tipo
	case tipo == "image/png" || tipo == "image/jpeg" || tipo == "image/gif" || tipo == "image/webp":
		if len(dados) > maxImagem {
			return invalido("A imagem passa de 5 MB. Tire a foto com menos resolução ou recorte a página.")
		}
		p.Arquivo, p.TipoArquivo = dados, tipo
	case strings.HasPrefix(tipo, "text/plain") || ext == ".txt" || ext == ".md" || ext == ".markdown":
		if !utf8.Valid(dados) {
			return invalido("O arquivo de texto não está em UTF-8. Abra e salve de novo como UTF-8, ou cole o texto.")
		}
		texto := strings.TrimSpace(string(dados))
		if p.Texto != "" {
			texto = p.Texto + "\n\n" + texto
		}
		p.Texto = texto
	default:
		return invalido("Formato não aceito. Envie PDF, TXT, Markdown ou uma imagem PNG, JPG, GIF ou WebP.")
	}
	return nil
}

// salvarCardsMaterial grava de novo cards que a pessoa tirou da lista e quis devolver.
func (s *Servidor) salvarCardsMaterial(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		Area   string            `json:"area"`
		Icone  string            `json:"icone"`
		Topico string            `json:"topico"`
		Quando string            `json:"quando"`
		Cards  []estudo.CardNovo `json:"cards"`
	}](w, r)
	if err != nil {
		return err
	}
	p.Area, p.Topico = strings.TrimSpace(p.Area), strings.TrimSpace(p.Topico)
	if err := tamanho("área", p.Area, 1, 60); err != nil {
		return err
	}
	if err := tamanho("tópico", p.Topico, 1, 100); err != nil {
		return err
	}
	if p.Quando != "hoje" && p.Quando != "amanha" {
		return invalido(`"quando" precisa ser "hoje" ou "amanha".`)
	}
	cards := estudo.LimparCards(p.Cards, 1)
	if len(cards) == 0 || len(cards) > maxCardsSalvo {
		return invalido("Marque de 1 a %d cards com pergunta e resposta.", maxCardsSalvo)
	}

	topicoID, gravados, err := s.gravarCardsMaterial(p.Area, p.Icone, p.Topico, p.Quando, cards)
	if err != nil {
		return err
	}
	return ok(w, map[string]any{"topico_id": topicoID, "quantidade": len(gravados), "cards": naoNulo(gravados)})
}

// gravarCardsMaterial cria a área e o tópico se preciso e grava os cards. Eles entram pela data
// (hoje ou amanhã), fora do limite diário de cards novos das aulas.
func (s *Servidor) gravarCardsMaterial(area, icone, topico, quando string, novos []estudo.CardNovo) (int64, []estudo.Card, error) {
	due := zeroHora // vence agora: entra na revisão de hoje
	if quando == "amanha" {
		due = estudo.InicioDeAmanha()
	}
	var topicoID int64
	var cards []estudo.Card
	err := s.banco.Transacao(func(tx *sql.Tx) error {
		areaID, err := estudo.AreaPorNome(tx, area, icone)
		if err != nil {
			return err
		}
		if topicoID, err = estudo.TopicoPorNome(tx, areaID, topico, "", "ativo"); err != nil {
			return err
		}
		ids := make([]int64, 0, len(novos))
		for _, c := range novos {
			// Origem "chat": no banco, é a dos cards avulsos que entram pela data (e não pelo
			// limite diário). Os do material funcionam igual, então usam a mesma origem.
			id, err := estudo.InserirCard(tx, topicoID, c, "chat", due)
			if err != nil {
				return err
			}
			ids = append(ids, id)
		}
		cards, err = estudo.CardsPorIDs(tx, ids)
		return err
	})
	return topicoID, cards, err
}
