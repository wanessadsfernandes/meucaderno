// Package ia faz os pedidos ao Claude: aulas, trilhas, perguntas novas, correção, chat e
// cards a partir do chat ou de um material de estudo.
package ia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/anthropics/anthropic-sdk-go/v2/shared/constant"
)

// Erro é uma falha ao falar com a IA, com uma mensagem que pode ir direto para a tela.
// SemConexao marca "sem internet": o frontend segue a revisão sem a IA em vez de mostrar erro.
type Erro struct {
	Msg        string
	SemConexao bool
}

func (e *Erro) Error() string { return e.Msg }

func novoErro(formato string, args ...any) *Erro { return &Erro{Msg: fmt.Sprintf(formato, args...)} }

// Cliente guarda a conexão com a API e os modelos escolhidos no .env.
type Cliente struct {
	api            anthropic.Client
	modelo         string
	modeloCorrecao string
}

// Novo cria o cliente. A chave vem da variável ANTHROPIC_API_KEY (o SDK lê sozinho).
// Os testes usam opcoes para apontar o cliente para um servidor falso.
func Novo(modelo, modeloCorrecao string, opcoes ...option.RequestOption) *Cliente {
	return &Cliente{api: anthropic.NewClient(opcoes...), modelo: modelo, modeloCorrecao: modeloCorrecao}
}

// Modelos que aceitam o "fallback" do servidor: se o pedido for recusado por engano,
// a API responde com outro modelo na mesma chamada, em vez de só recusar.
var comFallback = map[string]bool{
	"claude-opus-5-5": true, "claude-sonnet-5-5": true, "claude-opus-5": true,
	"claude-fable-5-2": true, "claude-fable-5-1": true,
}

// parametros monta o pedido comum a todas as chamadas.
func (c *Cliente) parametros(modelo, sistemaTxt string, maxTokens int64, esforco string,
	mensagens []anthropic.BetaMessageParam) anthropic.BetaMessageNewParams {
	p := anthropic.BetaMessageNewParams{
		Model:        anthropic.Model(modelo),
		MaxTokens:    maxTokens,
		System:       []anthropic.BetaTextBlockParam{{Text: sistemaTxt}},
		Messages:     mensagens,
		OutputConfig: anthropic.BetaOutputConfigParam{Effort: anthropic.BetaOutputConfigEffort(esforco)},
	}
	if comFallback[modelo] {
		p.Betas = []anthropic.AnthropicBeta{anthropic.AnthropicBetaServerSideFallback2026_07_01}
		p.Fallbacks = anthropic.BetaFallbacksParamUnion{OfDefault: constant.ValueOf[constant.Default]()}
	}
	return p
}

// gerarJSON pede uma resposta no formato do struct T e devolve o struct preenchido
// (o SDK gera o JSON Schema a partir de T).
func gerarJSON[T any](ctx context.Context, c *Cliente, prompt, modelo, esforco string, maxTokens int64) (*T, error) {
	return gerarJSONComBlocos[T](ctx, c, []anthropic.BetaContentBlockParamUnion{anthropic.NewBetaTextBlock(prompt)},
		modelo, esforco, maxTokens)
}

// gerarJSONComBlocos é o gerarJSON para quando a mensagem tem mais que texto: um PDF ou uma
// imagem vão como blocos próprios (o Claude lê o arquivo direto), seguidos do pedido em texto.
// Vai por streaming: sem ele, o SDK recusa pedidos com max_tokens alto ("streaming is required").
func gerarJSONComBlocos[T any](ctx context.Context, c *Cliente, blocos []anthropic.BetaContentBlockParamUnion,
	modelo, esforco string, maxTokens int64) (*T, error) {
	if os.Getenv("ANTHROPIC_API_KEY") == "" {
		return nil, semChave()
	}
	var resultado T
	p := c.parametros(modelo, sistema, maxTokens, esforco,
		[]anthropic.BetaMessageParam{anthropic.NewBetaUserMessage(blocos...)})
	p.OutputConfig.Format = anthropic.BetaJSONOutputFormatParam{Schema: &resultado}

	stream := c.api.Beta.Messages.NewStreaming(ctx, p)
	defer stream.Close()
	var resp anthropic.BetaMessage
	for stream.Next() {
		if err := resp.Accumulate(stream.Current()); err != nil {
			return nil, traduzirErro(err)
		}
	}
	if err := stream.Err(); err != nil {
		return nil, traduzirErro(err)
	}
	switch resp.StopReason {
	case anthropic.BetaStopReasonRefusal:
		return nil, novoErro("A IA não quis responder a este pedido. Tente reformular.")
	case anthropic.BetaStopReasonMaxTokens:
		return nil, novoErro("A resposta da IA ficou longa demais e foi cortada. Tente um assunto mais específico.")
	}
	for _, bloco := range resp.Content {
		if bloco.Type == "text" && json.Unmarshal([]byte(bloco.Text), &resultado) == nil {
			return &resultado, nil
		}
	}
	return nil, novoErro("A IA devolveu uma resposta em formato inesperado. Tente de novo.")
}

func semChave() *Erro {
	return novoErro("Chave da API ausente. Coloque ANTHROPIC_API_KEY no arquivo .env e reinicie o app.")
}

// traduzirErro transforma erros do SDK em mensagens para a tela.
func traduzirErro(err error) error {
	if errors.Is(err, context.Canceled) {
		return err // a pessoa fechou a aba ou cancelou: não é erro da IA
	}
	var apiErr *anthropic.Error
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case 401, 403:
			return novoErro("Chave da API inválida. Confira ANTHROPIC_API_KEY no arquivo .env e reinicie o app.")
		case 429:
			return novoErro("Muitas chamadas à IA em pouco tempo. Espere um minuto e tente de novo.")
		case 529:
			return novoErro("A IA está sobrecarregada agora. Tente de novo em alguns instantes.")
		}
		return novoErro("A IA respondeu com erro %d: %s", apiErr.StatusCode, apiErr.Message)
	}
	// Sem resposta HTTP nenhuma: o pedido nem chegou (sem internet, DNS, firewall...).
	return &Erro{Msg: fmt.Sprintf("Sem conexão com a IA. Confira sua internet. (%v)", err), SemConexao: true}
}
