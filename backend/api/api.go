// Package api liga o HTTP às regras: lê o pedido, chama o banco (pacote estudo) e a IA
// (pacote ia) e devolve JSON. As rotas e os formatos de JSON são o contrato com o frontend
// React (frontend/src/api.js): mudar um lado pede mudar o outro.
package api

import (
	"context"
	"io/fs"
	"net/http"
	"sync"

	"meucaderno/backend/estudo"
	"meucaderno/backend/ia"
)

// IA é o que a API usa do Claude. É uma interface para os testes usarem uma IA falsa.
type IA interface {
	CriarAula(ctx context.Context, assunto string, areas []string, areaFixa string) (*ia.Aula, error)
	SugerirTrilha(ctx context.Context, objetivo string, areas, existentes []string) (*ia.Trilha, error)
	GerarDesafios(ctx context.Context, topico, area string, nivel int, existentes []string, quantidade int) ([]estudo.CardNovo, error)
	Corrigir(ctx context.Context, card *estudo.Card, resposta string) (*ia.Correcao, error)
	CardsDoChat(ctx context.Context, pergunta, resposta string, topicos []estudo.TopicoResumido, card *estudo.Card) (*ia.CardsChat, error)
	CardsDoMaterial(ctx context.Context, p ia.PedidoMaterial, areas []string, topicos []estudo.TopicoResumido) (*ia.CardsMaterial, error)
	ResponderChat(ctx context.Context, mensagens []ia.MensagemChat, card *estudo.Card, escrever func(string)) error
	SugerirAssuntos(ctx context.Context, vaga, descricao string, areas []string, topicos []estudo.TopicoResumido) ([]ia.AssuntoSugerido, error)
	PerguntasEntrevista(ctx context.Context, topico, area string, nivel int, vaga, descricao string, existentes []string, quantidade int) ([]estudo.CardNovo, error)
	PerguntasDoMaterial(ctx context.Context, p ia.PedidoMaterialEntrevista, assuntos []estudo.TopicoResumido) ([]ia.PerguntaMaterial, error)
	FalaEntrevistadora(ctx context.Context, p ia.PedidoSimulado, podeAprofundar, ultima bool) (*ia.FalaIA, error)
	FeedbackSimulado(ctx context.Context, p ia.PedidoSimulado) (*ia.RetornoSimulado, error)
	AnalisePreparacao(ctx context.Context, p ia.PedidoAnalise) (*estudo.SinteseAnalise, error)
}

// Garante, na compilação, que *ia.Cliente satisfaz IA.
var _ IA = (*ia.Cliente)(nil)

// Servidor guarda as dependências dos handlers.
type Servidor struct {
	banco   *estudo.Banco
	ia      IA
	preparo preparo // tópicos de trilha que a IA está preparando em segundo plano
	// gerandoDesafios: só uma geração de perguntas novas por vez (senão a cota do dia dobra).
	gerandoDesafios sync.Mutex
}

// Novo monta todas as rotas. frontend é a pasta do React já compilado; nil no modo -dev
// (quem serve o frontend é o Vite) e nos testes.
func Novo(banco *estudo.Banco, cliente IA, frontend fs.FS) http.Handler {
	s := &Servidor{banco: banco, ia: cliente, preparo: preparo{ids: map[int64]bool{}, vagas: make(chan struct{}, maxPreparosJuntos)}}
	go s.prepararPendentes() // tópicos de trilha que ficaram sem aula
	mux := http.NewServeMux()

	mux.Handle("GET /api/estado", rota(s.estado))
	mux.Handle("POST /api/aprender", rota(s.aprender))
	mux.Handle("POST /api/topicos/{id}/comecar", rota(s.comecarTopico))
	mux.Handle("GET /api/topicos/{id}", rota(s.verTopico))
	mux.Handle("DELETE /api/topicos/{id}", rota(s.excluirTopico))
	mux.Handle("POST /api/trilhas/sugerir", rota(s.sugerirTrilha))
	mux.Handle("POST /api/trilhas", rota(s.salvarTrilha))
	mux.Handle("GET /api/sessao", rota(s.sessao))
	mux.Handle("POST /api/sessao/desafios", rota(s.gerarDesafios))
	mux.Handle("POST /api/sessao/escolhida", rota(s.sessaoEscolhida))
	mux.Handle("POST /api/sessao/escolhida/previa", rota(s.previaEscolhida))
	mux.Handle("POST /api/cards/{id}/conferir", rota(s.conferir))
	mux.Handle("GET /api/cards/{id}/teoria", rota(s.teoriaDoCard))
	mux.Handle("POST /api/cards/{id}/corrigir", rota(s.corrigir))
	mux.Handle("POST /api/cards/{id}/avaliar", rota(s.avaliar))
	mux.Handle("POST /api/cards/excluir", rota(s.excluirCards))
	mux.Handle("PATCH /api/cards/{id}", rota(s.editarCard))
	mux.Handle("POST /api/chat", rota(s.chat))
	mux.Handle("POST /api/chat/cards", rota(s.cardsDoChat))
	mux.Handle("GET /api/conversas", rota(s.listarConversas))
	// "atual" é mais específico que {id}, então tem precedência.
	mux.Handle("GET /api/conversas/atual", rota(s.conversaAtual))
	mux.Handle("GET /api/conversas/{id}", rota(s.verConversa))
	mux.Handle("DELETE /api/conversas/{id}", rota(s.excluirConversa))
	mux.Handle("POST /api/material/gerar", rota(s.gerarCardsMaterial))
	mux.Handle("POST /api/material/salvar", rota(s.salvarCardsMaterial))
	mux.Handle("GET /api/desempenho", rota(s.desempenho))
	mux.Handle("GET /api/preparacao", rota(s.verPreparacao))
	mux.Handle("POST /api/preparacao", rota(s.criarPreparacao))
	mux.Handle("PATCH /api/preparacao", rota(s.editarPreparacao))
	mux.Handle("POST /api/preparacao/sugerir", rota(s.sugerirAssuntos))
	mux.Handle("POST /api/preparacao/assuntos", rota(s.incluirAssuntos))
	mux.Handle("POST /api/preparacao/encerrar", rota(s.encerrarPreparacao))
	mux.Handle("POST /api/preparacao/rodada", rota(s.rodada))
	mux.Handle("POST /api/preparacao/materiais", rota(s.anexarMaterial))
	mux.Handle("POST /api/preparacao/simulados", rota(s.comecarSimulado))
	mux.Handle("GET /api/preparacao/simulados/{id}", rota(s.verSimulado))
	mux.Handle("DELETE /api/preparacao/simulados/{id}", rota(s.descartarSimulado))
	mux.Handle("POST /api/preparacao/simulados/{id}/responder", rota(s.responderSimulado))
	mux.Handle("POST /api/preparacao/simulados/{id}/encerrar", rota(s.encerrarSimulado))
	mux.Handle("GET /api/preparacoes", rota(s.preparacoesAnteriores))
	mux.Handle("GET /api/preparacoes/{id}/analise", rota(s.verAnalise))
	// Qualquer outro /api/... é 404 em JSON (sem isto cairia no frontend e voltaria HTML).
	mux.Handle("/api/", rota(func(http.ResponseWriter, *http.Request) error {
		return falha(http.StatusNotFound, "Rota não encontrada.")
	}))

	// O resto é o frontend.
	if frontend != nil {
		mux.Handle("/", http.FileServerFS(frontend))
	} else {
		mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "Aqui roda só a API. No modo -dev, abra o frontend em http://localhost:5173", http.StatusNotFound)
		})
	}
	// Recusa POST/PATCH/DELETE vindos de outro site aberto no navegador (o servidor é local,
	// mas qualquer página poderia mandar pedidos para localhost).
	return http.NewCrossOriginProtection().Handler(mux)
}
