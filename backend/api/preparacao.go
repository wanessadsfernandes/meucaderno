package api

// Preparação para entrevista (aba Entrevista): criar a partir da vaga, o painel, as rodadas e os
// materiais. Os assuntos são tópicos comuns; as perguntas de entrevista de cada um a IA escreve em
// segundo plano, como o preparo das trilhas (preparo.go).

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"meucaderno/backend/estudo"
	"meucaderno/backend/ia"
)

const (
	maxAssuntos      = 15
	maxDescricaoVaga = 20_000
	// Quando faltam perguntas novas, a rodada pede mais destes assuntos (os mais fracos).
	assuntosAReforcar  = 3
	perguntasDoReforco = 5
)

var quantidadesMaterialEntrevista = []int{10, 20, 30, 0} // 0 = todas (até ia.MaxPerguntasMaterial)

// assuntoPedido é um assunto da tela: um tópico que já existe (TopicoID) ou um novo.
type assuntoPedido struct {
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
	Area      string `json:"area"`
	Icone     string `json:"icone"`
	TopicoID  int64  `json:"topico_id"`
	Nivel     int    `json:"nivel"`
}

func (s *Servidor) verPreparacao(w http.ResponseWriter, _ *http.Request) error {
	var painel *estudo.PainelPreparacao
	err := s.banco.Transacao(func(tx *sql.Tx) (err error) {
		painel, err = estudo.LerPainel(tx)
		return err
	})
	if err != nil {
		return err
	}
	if painel != nil {
		for i := range painel.Assuntos {
			painel.Assuntos[i].Preparando = s.preparo.tem(painel.Assuntos[i].ID)
		}
	}
	return ok(w, map[string]any{"preparacao": painel})
}

func lerVaga(vaga, descricao string) error {
	if err := tamanho("vaga", strings.TrimSpace(vaga), 2, 120); err != nil {
		return err
	}
	if utf8.RuneCountInString(descricao) > maxDescricaoVaga {
		return invalido("A descrição da vaga é longa demais. Mande até %d caracteres.", maxDescricaoVaga)
	}
	return nil
}

// validarDados confere o que se escreve ao criar ou editar a preparação.
func validarDados(vaga, data, descricao string) error {
	if err := lerVaga(vaga, descricao); err != nil {
		return err
	}
	if !estudo.DataEntrevistaValida(data) {
		return invalido("Escolha a data da entrevista, de hoje até um ano para frente.")
	}
	return nil
}

// sugerirAssuntos pede à IA o que costuma cair na entrevista, marcando o que já está no caderno.
func (s *Servidor) sugerirAssuntos(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		Vaga      string `json:"vaga"`
		Descricao string `json:"descricao"`
	}](w, r)
	if err != nil {
		return err
	}
	if err := lerVaga(p.Vaga, p.Descricao); err != nil {
		return err
	}
	var areas []string
	var topicos []estudo.TopicoResumido
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		if areas, err = estudo.NomesAreas(tx); err != nil {
			return err
		}
		topicos, err = estudo.TopicosResumidos(tx)
		return err
	})
	if err != nil {
		return err
	}
	sugeridos, err := s.ia.SugerirAssuntos(r.Context(), p.Vaga, strings.TrimSpace(p.Descricao), areas, topicos)
	if err != nil {
		return err
	}
	itens := make([]assuntoPedido, 0, len(sugeridos))
	for _, a := range sugeridos {
		item := assuntoPedido{Nome: strings.TrimSpace(a.Nome), Descricao: a.Descricao, Area: a.Area, Icone: a.Icone}
		// Confia no id só se ele existe; um nome igual a um tópico do caderno também conta.
		for _, t := range topicos {
			if t.ID == a.TopicoID || strings.EqualFold(t.Nome, item.Nome) {
				item.TopicoID, item.Nome, item.Area, item.Nivel = t.ID, t.Nome, t.Area, t.Nivel
				break
			}
		}
		if item.Nome != "" {
			itens = append(itens, item)
		}
	}
	return ok(w, map[string]any{"assuntos": itens})
}

// gravarAssuntos devolve os ids dos tópicos: os existentes como estão, os novos criados na fila
// (a IA escreve a aula deles em segundo plano). Devolve ErrInvalido se um id não existe.
func gravarAssuntos(tx *sql.Tx, assuntos []assuntoPedido) ([]int64, error) {
	ids := []int64{}
	for _, a := range assuntos {
		if a.TopicoID > 0 {
			if _, err := estudo.ObterTopico(tx, a.TopicoID); errors.Is(err, estudo.ErrNaoEncontrado) {
				return nil, estudo.ErrInvalido
			} else if err != nil {
				return nil, err
			}
			ids = append(ids, a.TopicoID)
			continue
		}
		areaID, err := estudo.AreaPorNome(tx, a.Area, cmp.Or(a.Icone, "livro"))
		if err != nil {
			return nil, err
		}
		id, err := estudo.TopicoPorNome(tx, areaID, a.Nome, a.Descricao, "fila")
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return slices.Compact(slices.Sorted(slices.Values(ids))), nil
}

func validarAssuntos(assuntos []assuntoPedido) error {
	if len(assuntos) == 0 || len(assuntos) > maxAssuntos {
		return invalido("Escolha de 1 a %d assuntos.", maxAssuntos)
	}
	for _, a := range assuntos {
		if a.TopicoID > 0 {
			continue
		}
		if err := tamanho("assunto", strings.TrimSpace(a.Nome), 2, 100); err != nil {
			return err
		}
		if err := tamanho("área", strings.TrimSpace(a.Area), 0, 60); err != nil {
			return err
		}
	}
	return nil
}

func (s *Servidor) criarPreparacao(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		Vaga      string          `json:"vaga"`
		Data      string          `json:"data_entrevista"`
		Descricao string          `json:"descricao_vaga"`
		Assuntos  []assuntoPedido `json:"assuntos"`
	}](w, r)
	if err != nil {
		return err
	}
	if err := validarDados(p.Vaga, p.Data, p.Descricao); err != nil {
		return err
	}
	if err := validarAssuntos(p.Assuntos); err != nil {
		return err
	}
	var ids []int64
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		id, err := estudo.CriarPreparacao(tx, p.Vaga, p.Data, p.Descricao)
		if err != nil {
			return err
		}
		if ids, err = gravarAssuntos(tx, p.Assuntos); err != nil {
			return err
		}
		return estudo.IncluirNaPreparacao(tx, id, ids)
	})
	if err != nil {
		return erroDaPreparacao(err)
	}
	s.prepararAssuntos(ids, estudo.PerguntasPorAssunto, true)
	return ok(w, okTrue)
}

// editarPreparacao troca vaga, data e descrição da preparação ativa.
func (s *Servidor) editarPreparacao(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		Vaga      string `json:"vaga"`
		Data      string `json:"data_entrevista"`
		Descricao string `json:"descricao_vaga"`
	}](w, r)
	if err != nil {
		return err
	}
	if err := validarDados(p.Vaga, p.Data, p.Descricao); err != nil {
		return err
	}
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		return estudo.EditarPreparacao(tx, p.Vaga, p.Data, p.Descricao)
	})
	if err != nil {
		return erroDaPreparacao(err)
	}
	return ok(w, okTrue)
}

func (s *Servidor) incluirAssuntos(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		Assuntos []assuntoPedido `json:"assuntos"`
	}](w, r)
	if err != nil {
		return err
	}
	if err := validarAssuntos(p.Assuntos); err != nil {
		return err
	}
	var ids []int64
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		prep, err := ativa(tx)
		if err != nil {
			return err
		}
		if ids, err = gravarAssuntos(tx, p.Assuntos); err != nil {
			return err
		}
		return estudo.IncluirNaPreparacao(tx, prep.ID, ids)
	})
	if err != nil {
		return erroDaPreparacao(err)
	}
	s.prepararAssuntos(ids, estudo.PerguntasPorAssunto, true)
	return ok(w, okTrue)
}

func (s *Servidor) encerrarPreparacao(w http.ResponseWriter, _ *http.Request) error {
	if err := s.banco.Transacao(estudo.EncerrarPreparacao); err != nil {
		return err
	}
	return ok(w, okTrue)
}

// ativa devolve a preparação ativa ou ErrNaoEncontrado.
func ativa(tx *sql.Tx) (*estudo.Preparacao, error) {
	p, err := estudo.PreparacaoAtiva(tx)
	if err == nil && p == nil {
		err = estudo.ErrNaoEncontrado
	}
	return p, err
}

// erroDaPreparacao traduz os erros de regra para a tela.
func erroDaPreparacao(err error) error {
	switch {
	case errors.Is(err, estudo.ErrJaExiste):
		return falha(http.StatusConflict, "Já existe uma preparação ativa. Encerre a atual para começar outra.")
	case errors.Is(err, estudo.ErrNaoEncontrado):
		return falha(http.StatusNotFound, "Não há preparação ativa.")
	case errors.Is(err, estudo.ErrInvalido):
		return invalido("Algum assunto escolhido não existe mais. Atualize a página e tente de novo.")
	}
	return err
}

// rodada devolve o que falta da rodada aberta ou monta a próxima e, se as perguntas novas estão
// acabando, pede mais em segundo plano.
func (s *Servidor) rodada(w http.ResponseWriter, r *http.Request) error {
	p, err := lerCorpo[struct {
		SoFracos bool `json:"so_fracos"`
	}](w, r)
	if err != nil {
		return err
	}
	var cards []estudo.Card
	var comp estudo.Composicao
	var reforcar []int64
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		prep, err := ativa(tx)
		if err != nil {
			return err
		}
		if cards, comp, err = estudo.ProximaRodada(tx, prep.ID, p.SoFracos); err != nil {
			return err
		}
		assuntos, err := estudo.AssuntosDaPreparacao(tx, prep.ID)
		if err != nil {
			return err
		}
		reforcar = assuntosParaReforco(assuntos)
		return nil
	})
	if err != nil {
		return erroDaPreparacao(err)
	}
	s.prepararAssuntos(reforcar, perguntasDoReforco, false)
	return ok(w, map[string]any{"cards": naoNulo(cards), "composicao": comp})
}

// assuntosParaReforco: com menos de MinimoNovasNaFila perguntas novas no total, os assuntos mais
// fracos (os não treinados contam como os mais fracos) ganham mais perguntas.
func assuntosParaReforco(assuntos []estudo.AssuntoPreparacao) []int64 {
	novas := 0
	for _, a := range assuntos {
		novas += a.Novas
	}
	if novas >= estudo.MinimoNovasNaFila {
		return nil
	}
	ordem := slices.Clone(assuntos)
	slices.SortStableFunc(ordem, func(a, b estudo.AssuntoPreparacao) int {
		return cmp.Compare(acertoOuZero(a.Acerto), acertoOuZero(b.Acerto))
	})
	ids := []int64{}
	for _, a := range ordem[:min(len(ordem), assuntosAReforcar)] {
		ids = append(ids, a.ID)
	}
	return ids
}

func acertoOuZero(acerto *int) int {
	if acerto == nil {
		return 0
	}
	return *acerto
}

// prepararAssuntos dispara, por tópico, a aula (se ainda não tem) e "quantidade" perguntas de
// entrevista. Usa as vagas e as marcas do preparo das trilhas: o painel mostra "preparando".
// Com esperar, um tópico que já está sendo preparado (por uma trilha) entra quando ele terminar;
// sem, fica de fora (o reforço da rodada é pedido de novo na próxima).
func (s *Servidor) prepararAssuntos(ids []int64, quantidade int, esperar bool) {
	for _, id := range ids {
		marcou := s.preparo.marcar(id)
		if !marcou && !esperar {
			continue
		}
		go func() {
			for !marcou {
				time.Sleep(time.Second)
				marcou = s.preparo.marcar(id)
			}
			defer s.preparo.desmarcar(id)
			s.preparo.vagas <- struct{}{}
			defer func() { <-s.preparo.vagas }()
			ctx, cancelar := context.WithTimeout(context.Background(), 4*time.Minute)
			defer cancelar()
			if err := s.perguntasDoAssunto(ctx, id, quantidade); err != nil {
				log.Printf("perguntas de entrevista do tópico %d: %v", id, err)
			}
		}()
	}
}

// perguntasDoAssunto: as perguntas não dependem da aula. Se ela falhar, o tópico entra ativo
// sem aula (como os criados por material) e a aula fica para quando ele for aberto.
func (s *Servidor) perguntasDoAssunto(ctx context.Context, topicoID int64, quantidade int) error {
	if _, err := s.aulaECards(ctx, "", topicoID); err != nil {
		log.Printf("aula do tópico %d: %v", topicoID, err)
		if err := s.banco.Transacao(func(tx *sql.Tx) error { return estudo.AtivarTopico(tx, topicoID) }); err != nil {
			return err
		}
	}
	var prep *estudo.Preparacao
	var topico *estudo.Topico
	var existentes []string
	err := s.banco.Transacao(func(tx *sql.Tx) (err error) {
		if prep, err = ativa(tx); err != nil {
			return err
		}
		if topico, err = estudo.ObterTopico(tx, topicoID); err != nil {
			return err
		}
		existentes, err = estudo.PerguntasDoTopico(tx, topicoID)
		return err
	})
	if err != nil {
		return err
	}
	cards, err := s.ia.PerguntasEntrevista(ctx, topico.Nome, topico.Area, topico.Nivel, prep.Vaga, prep.DescricaoVaga, existentes, quantidade)
	if err != nil {
		return err
	}
	return s.banco.Transacao(func(tx *sql.Tx) error {
		_, err := estudo.InserirPerguntas(tx, topicoID, cards)
		return err
	})
}

// anexarMaterial recebe um material (texto ou arquivo) e grava as perguntas que a IA tirou dele.
// Do material fica só o registro: nome, tipo e quantas perguntas saíram.
func (s *Servidor) anexarMaterial(w http.ResponseWriter, r *http.Request) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxCorpo)
	if err := r.ParseMultipartForm(maxCorpo); err != nil {
		var grande *http.MaxBytesError
		if errors.As(err, &grande) {
			return invalido("O arquivo é grande demais. Envie um PDF de até 20 MB ou uma imagem de até 5 MB.")
		}
		return invalido("Pedido inválido: %v", err)
	}
	p, registro, err := lerMaterialEntrevista(r)
	if err != nil {
		return err
	}

	var assuntos []estudo.TopicoResumido
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		prep, err := ativa(tx)
		if err != nil {
			return err
		}
		p.Vaga = prep.Vaga
		if assuntos, err = resumoDosAssuntos(tx, prep.ID); err != nil {
			return err
		}
		if p.TopicoID > 0 && !slices.ContainsFunc(assuntos, func(t estudo.TopicoResumido) bool { return t.ID == p.TopicoID }) {
			return estudo.ErrInvalido
		}
		return nil
	})
	if err != nil {
		return erroDaPreparacao(err)
	}

	perguntas, err := s.ia.PerguntasDoMaterial(r.Context(), p, assuntos)
	if err != nil {
		return err
	}
	if p.TopicoID > 0 { // o assunto foi escolhido: nenhuma pergunta vai para outro
		for i := range perguntas {
			perguntas[i].TopicoID = p.TopicoID
		}
	}
	if len(perguntas) == 0 {
		return falha(http.StatusUnprocessableEntity,
			"A IA não encontrou perguntas neste material. Confira se o texto ou o arquivo está legível, ou troque o modo.")
	}
	novos := 0
	err = s.banco.Transacao(func(tx *sql.Tx) error {
		prep, err := ativa(tx)
		if err != nil {
			return err
		}
		porTopico, criados, err := distribuirPerguntas(tx, perguntas, assuntos)
		if err != nil {
			return err
		}
		novos = len(criados)
		if err := estudo.IncluirNaPreparacao(tx, prep.ID, criados); err != nil {
			return err
		}
		for topicoID, cards := range porTopico {
			if _, err := estudo.InserirPerguntas(tx, topicoID, cards); err != nil {
				return err
			}
		}
		registro.Perguntas = len(perguntas)
		return estudo.RegistrarMaterial(tx, prep.ID, registro)
	})
	if err != nil {
		return erroDaPreparacao(err)
	}
	return ok(w, map[string]any{"perguntas": len(perguntas), "assuntos_novos": novos})
}

// distribuirPerguntas agrupa as perguntas por tópico. As que não cabem em nenhum assunto criam um
// tópico novo (ativo, sem aula), devolvido em criados para entrar na preparação.
func distribuirPerguntas(tx *sql.Tx, perguntas []ia.PerguntaMaterial, assuntos []estudo.TopicoResumido) (map[int64][]estudo.CardNovo, []int64, error) {
	validos := map[int64]bool{}
	for _, t := range assuntos {
		validos[t.ID] = true
	}
	porTopico := map[int64][]estudo.CardNovo{}
	criados := []int64{}
	for _, pm := range perguntas {
		id := pm.TopicoID
		if !validos[id] {
			nome := cmp.Or(strings.TrimSpace(pm.NovoAssunto.Nome), "Perguntas do material")
			areaID, err := estudo.AreaPorNome(tx, pm.NovoAssunto.Area, pm.NovoAssunto.Icone)
			if err != nil {
				return nil, nil, err
			}
			if id, err = estudo.TopicoPorNome(tx, areaID, nome, "", "ativo"); err != nil {
				return nil, nil, err
			}
			if !slices.Contains(criados, id) {
				criados = append(criados, id)
			}
		}
		porTopico[id] = append(porTopico[id], pm.Card)
	}
	return porTopico, criados, nil
}

// resumoDosAssuntos é a lista de assuntos no formato que a IA recebe.
func resumoDosAssuntos(tx *sql.Tx, preparacaoID int64) ([]estudo.TopicoResumido, error) {
	assuntos, err := estudo.AssuntosDaPreparacao(tx, preparacaoID)
	if err != nil {
		return nil, err
	}
	lista := make([]estudo.TopicoResumido, len(assuntos))
	for i, a := range assuntos {
		lista[i] = estudo.TopicoResumido{ID: a.ID, Nome: a.Nome, Nivel: a.Nivel, Status: a.Status, Area: a.Area}
	}
	return lista, nil
}

// lerMaterialEntrevista confere o formulário e devolve o pedido para a IA e o registro do material.
func lerMaterialEntrevista(r *http.Request) (ia.PedidoMaterialEntrevista, estudo.MaterialPreparacao, error) {
	campo := func(nome string) string { return strings.TrimSpace(r.FormValue(nome)) }
	// guardarArquivo (material.go) já sabe ler e conferir o arquivo; o pedido aproveita o resultado.
	base := ia.PedidoMaterial{Texto: campo("texto")}
	registro := estudo.MaterialPreparacao{Nome: "Texto colado", Tipo: "Texto", Modo: campo("modo")}
	p := ia.PedidoMaterialEntrevista{Modo: registro.Modo, Foco: campo("foco")}

	arquivo, cab, err := r.FormFile("arquivo")
	switch {
	case errors.Is(err, http.ErrMissingFile):
	case err != nil:
		return p, registro, invalido("Não consegui ler o arquivo: %v", err)
	default:
		defer arquivo.Close()
		dados, err := io.ReadAll(arquivo)
		if err != nil {
			return p, registro, invalido("Não consegui ler o arquivo: %v", err)
		}
		if err := guardarArquivo(&base, cab.Filename, dados); err != nil {
			return p, registro, err
		}
		registro.Nome, registro.Tipo = cab.Filename, descreverArquivo(base.TipoArquivo, cab.Size)
	}
	p.Texto, p.Arquivo, p.TipoArquivo = base.Texto, base.Arquivo, base.TipoArquivo

	if p.Modo != "extrair" && p.Modo != "criar" {
		return p, registro, invalido(`"modo" precisa ser "extrair" ou "criar".`)
	}
	if n := utf8.RuneCountInString(p.Texto); n > maxTexto {
		return p, registro, invalido("O texto é longo demais (%d caracteres). Mande até %d, ou divida em partes.", n, maxTexto)
	}
	if p.Arquivo == nil && utf8.RuneCountInString(p.Texto) < minTexto {
		return p, registro, invalido("Cole um texto (pelo menos %d caracteres) ou envie um arquivo.", minTexto)
	}
	if err := tamanho("foco", p.Foco, 0, 300); err != nil {
		return p, registro, err
	}
	if p.Quantidade, err = strconv.Atoi(campo("quantidade")); err != nil || !slices.Contains(quantidadesMaterialEntrevista, p.Quantidade) {
		return p, registro, invalido("Quantidade inválida: escolha 10, 20, 30 ou todas.")
	}
	if id := campo("topico_id"); id != "" && id != "0" {
		if p.TopicoID, err = strconv.ParseInt(id, 10, 64); err != nil || p.TopicoID <= 0 {
			return p, registro, invalido("Assunto inválido.")
		}
	}
	return p, registro, nil
}

// descreverArquivo escreve "PDF · 3,1 MB", "Imagem · 800 KB" ou "Texto".
func descreverArquivo(tipo string, tamanho int64) string {
	nome := "Texto"
	switch {
	case tipo == "application/pdf":
		nome = "PDF"
	case strings.HasPrefix(tipo, "image/"):
		nome = "Imagem"
	}
	if tamanho >= 1<<20 {
		return fmt.Sprintf("%s · %s MB", nome, strings.Replace(fmt.Sprintf("%.1f", float64(tamanho)/(1<<20)), ".", ",", 1))
	}
	return fmt.Sprintf("%s · %d KB", nome, max(1, tamanho>>10))
}
