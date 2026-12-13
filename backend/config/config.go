// Package config lê as configurações do app: primeiro o arquivo .env, depois as variáveis de ambiente.
package config

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

// Config junta tudo o que pode mudar sem recompilar.
type Config struct {
	Modelo         string // aulas, perguntas novas e chat
	ModeloCorrecao string // correção das respostas escritas
	NovosPorDia    int    // cards novos de aulas por dia
	Banco          string // arquivo SQLite (quando não há TursoURL)
	TursoURL       string // libsql://... de um banco no Turso; vence o Banco
	TokenTurso     string // token do banco no Turso
	Host           string // 127.0.0.1 no PC; 0.0.0.0 dentro de um container
	Porta          int
	Login          string // auto, sim ou nao (pacote acesso)
	AtrasDeProxy   bool   // IP e HTTPS vêm dos cabeçalhos X-Forwarded-* (Render)
	RedefinirSenha bool   // apaga a senha ao subir, para criar outra com um código novo
}

// CarregarEnv lê um arquivo no formato CHAVE=valor e coloca cada par nas variáveis de ambiente.
// Uma variável que já existe no ambiente vence o arquivo (útil em testes e em containers).
// Se o arquivo não existir, não é erro: as variáveis de ambiente e os padrões bastam.
func CarregarEnv(caminho string) error {
	arquivo, err := os.Open(caminho)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer arquivo.Close()

	leitor := bufio.NewScanner(arquivo)
	for leitor.Scan() {
		linha := strings.TrimSpace(leitor.Text())
		if linha == "" || strings.HasPrefix(linha, "#") {
			continue
		}
		chave, valor, achou := strings.Cut(linha, "=")
		if !achou {
			continue
		}
		chave = strings.TrimSpace(chave)
		valor = strings.Trim(strings.TrimSpace(valor), `"'`)
		if _, jaExiste := os.LookupEnv(chave); !jaExiste {
			os.Setenv(chave, valor)
		}
	}
	return leitor.Err()
}

// Ler monta a Config a partir das variáveis de ambiente, com valores padrão.
func Ler() Config {
	modelo := texto("MODELO", "claude-opus-5-5")
	return Config{
		Modelo:         modelo,
		ModeloCorrecao: texto("MODELO_CORRECAO", modelo),
		NovosPorDia:    numero("NOVOS_POR_DIA", 30),
		Banco:          texto("BANCO", "estudos.db"),
		TursoURL:       texto("TURSO_URL", ""),
		TokenTurso:     texto("TURSO_TOKEN", ""),
		Host:           texto("HOST", "127.0.0.1"),
		Porta:          numero("PORTA", 8000),
		Login:          texto("LOGIN", "auto"),
		AtrasDeProxy:   ligado("ATRAS_DE_PROXY"),
		RedefinirSenha: ligado("REDEFINIR_SENHA"),
	}
}

func texto(chave, padrao string) string {
	if v := strings.TrimSpace(os.Getenv(chave)); v != "" {
		return v
	}
	return padrao
}

func numero(chave string, padrao int) int {
	n, err := strconv.Atoi(os.Getenv(chave))
	if err != nil || n <= 0 {
		return padrao
	}
	return n
}

// ligado aceita 1, true, t e as variações de caixa (strconv.ParseBool).
func ligado(chave string) bool {
	v, _ := strconv.ParseBool(strings.TrimSpace(os.Getenv(chave)))
	return v
}
