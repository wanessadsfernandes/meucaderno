package ia

import (
	"context"
	"encoding/base64"
	"fmt"
	"slices"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"

	"meucaderno/backend/estudo"
)

// PedidoMaterial é o material que a pessoa mandou e as opções que ela escolheu na tela.
type PedidoMaterial struct {
	Texto       string   // texto colado (ou lido de um .txt/.md)
	Arquivo     []byte   // PDF ou imagem; nil quando o material é só texto
	TipoArquivo string   // "application/pdf", "image/png", "image/jpeg", "image/gif" ou "image/webp"
	Area        string   // vazio: a IA escolhe
	Topico      string   // vazio: a IA sugere
	Quantidade  int      // quantos cards pedir
	Nivel       int      // 1 a 5; 0 = automático
	Tipos       []string // tipos aceitos: flash, multipla, aberta
	Foco        string   // opcional: "só os comandos", "cai na prova de quinta"...
	Evitar      []string // perguntas já geradas (no "Gerar outros"), para não repetir
}

// CardsMaterial é o que volta para a tela: onde guardar e os cards, ainda sem salvar.
type CardsMaterial struct {
	Area   string            `json:"area"`
	Icone  string            `json:"icone" jsonschema:"enum=idioma,enum=redes,enum=banco,enum=terminal,enum=codigo,enum=seguranca,enum=nuvem,enum=livro"`
	Topico string            `json:"topico"`
	Cards  []estudo.CardNovo `json:"cards"`
}

// TiposCard são os formatos de card que existem, na ordem em que aparecem na tela.
var TiposCard = []string{"flash", "multipla", "aberta"}

var nomeTipo = map[string]string{"flash": `"flash" (flip the card)`, "multipla": `"multipla" (multiple choice)`, "aberta": `"aberta" (written answer)`}

// CardsDoMaterial cria cards só com o que está no material. Os cards não são salvos aqui:
// a pessoa confere, edita e escolhe quais entram (isso é com a API).
func (c *Cliente) CardsDoMaterial(ctx context.Context, p PedidoMaterial, areas []string, topicos []estudo.TopicoResumido) (*CardsMaterial, error) {
	blocos := append(blocosDoArquivo(p.Arquivo, p.TipoArquivo), anthropic.NewBetaTextBlock(promptMaterial(p, areas, topicos)))

	// Cada card ocupa uns 250 a 400 tokens; 30 cards cabem folgados em 16 mil.
	res, err := gerarJSONComBlocos[CardsMaterial](ctx, c, blocos, c.modelo, "medium", 16000)
	if err != nil {
		return nil, err
	}

	nivelPadrao := max(1, p.Nivel)
	res.Cards = ajustarTipos(estudo.LimparCards(res.Cards, nivelPadrao), p.Tipos)
	if p.Nivel > 0 {
		for i := range res.Cards {
			res.Cards[i].Nivel = p.Nivel // nível escolhido na tela vale mais que o da IA
		}
	}
	res.Cards = res.Cards[:min(len(res.Cards), p.Quantidade)]
	if p.Area != "" {
		res.Area = p.Area
	}
	if p.Topico != "" {
		res.Topico = p.Topico
	}
	res.Area, res.Topico = strings.TrimSpace(res.Area), strings.TrimSpace(res.Topico)
	if res.Area == "" {
		res.Area = "Geral"
	}
	if res.Topico == "" {
		res.Topico = "Material de estudo"
	}
	if res.Icone == "" {
		res.Icone = "livro"
	}
	return res, nil
}

// blocosDoArquivo põe o PDF ou a imagem como bloco próprio (o Claude lê o arquivo direto); o pedido
// em texto vem depois: documento antes da pergunta costuma dar respostas melhores.
func blocosDoArquivo(arquivo []byte, tipo string) []anthropic.BetaContentBlockParamUnion {
	dados := base64.StdEncoding.EncodeToString(arquivo)
	switch {
	case tipo == "application/pdf":
		return []anthropic.BetaContentBlockParamUnion{anthropic.NewBetaDocumentBlock(anthropic.BetaBase64PDFSourceParam{Data: dados})}
	case strings.HasPrefix(tipo, "image/"):
		return []anthropic.BetaContentBlockParamUnion{anthropic.NewBetaImageBlock(anthropic.BetaBase64ImageSourceParam{
			Data: dados, MediaType: anthropic.BetaBase64ImageSourceMediaType(tipo)})}
	}
	return nil
}

func promptMaterial(p PedidoMaterial, areas []string, topicos []estudo.TopicoResumido) string {
	var b strings.Builder

	if p.Arquivo != nil {
		b.WriteString("The file above is the learner's study material.\n")
	}
	if p.Texto != "" {
		fmt.Fprintf(&b, "The learner's study material:\n<material>\n%s\n</material>\n", p.Texto)
	}

	fmt.Fprintf(&b, `
Create %d review cards from this material.
- Use ONLY what is in the material: do not add outside facts. If it does not yield %d good cards, make fewer.
- Cover the most important ideas in the material, without repeating the same idea in two cards.
- Write the questions in Brazilian Portuguese, even if the material is in another language, unless the language itself is the subject.
`, p.Quantidade, p.Quantidade)

	if p.Nivel > 0 {
		fmt.Fprintf(&b, "- All cards at level %d of the scale.\n", p.Nivel)
	} else {
		b.WriteString("- Automatic level: start with the basics (levels 1 and 2) and go up as far as the material allows.\n")
	}

	permitidos := make([]string, 0, len(p.Tipos))
	for _, t := range p.Tipos {
		permitidos = append(permitidos, nomeTipo[t])
	}
	fmt.Fprintf(&b, "- Allowed card types: %s. If the level calls for a type that is not listed here, use the closest allowed one.\n",
		strings.Join(permitidos, ", "))

	if p.Foco != "" {
		fmt.Fprintf(&b, "- The learner asked for this focus: %s\n", p.Foco)
	}
	if len(p.Evitar) > 0 {
		fmt.Fprintf(&b, "- These questions already exist; write different ones (do not repeat or rephrase them):\n  - %s\n",
			strings.Join(p.Evitar, "\n  - "))
	}

	b.WriteString("\nWhere to file them:\n")
	if p.Area != "" {
		fmt.Fprintf(&b, "- \"area\": use exactly %q. For \"icone\", pick the one that matches it.\n", p.Area)
	} else {
		fmt.Fprintf(&b, "- \"area\": areas the learner already has: %s. Reuse one if the material fits; "+
			"otherwise, create a short name in Portuguese (e.g. Inglês, Redes, SQL, Linux, Python, Segurança).\n", listaAreas(areas))
	}
	if p.Topico != "" {
		fmt.Fprintf(&b, "- \"topico\": use exactly %q.\n", p.Topico)
	} else {
		var nomes []string
		for _, t := range topicos {
			if p.Area == "" || strings.EqualFold(t.Area, p.Area) {
				nomes = append(nomes, fmt.Sprintf("%s (%s)", t.Nome, t.Area))
			}
		}
		existentes := "(none)"
		if len(nomes) > 0 {
			existentes = strings.Join(nomes, ", ")
		}
		fmt.Fprintf(&b, "- \"topico\": a short, specific name for the subject of the material (up to 5 words). "+
			"Topics the learner already has: %s. If the material belongs to one of them, use the same name.\n", existentes)
	}

	fmt.Fprintf(&b, "\n%s\n\n%s", escala, regrasCard)
	return b.String()
}

// ajustarTipos troca o formato dos cards que vieram num tipo não escolhido na tela.
// Múltipla e escrita viram "virar o card" (a resposta continua servindo); um card de virar,
// se esse tipo não foi escolhido, vira escrita. Sem conversão possível, o card sai.
func ajustarTipos(cards []estudo.CardNovo, permitidos []string) []estudo.CardNovo {
	pode := func(t string) bool { return slices.Contains(permitidos, t) }
	bons := []estudo.CardNovo{}
	for _, c := range cards {
		switch {
		case pode(c.Tipo):
		case c.Tipo != "flash" && pode("flash"):
			c.Tipo, c.Opcoes, c.Correta = "flash", []string{}, -1
		case c.Tipo == "flash" && pode("aberta"):
			c.Tipo = "aberta"
		default:
			continue // só múltipla foi escolhida e este card não tem alternativas
		}
		bons = append(bons, c)
	}
	return bons
}
