package acesso

import (
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"math/big"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

// SenhaMinima é o tamanho mínimo da senha, em caracteres.
const SenhaMinima = 10

// O bcrypt só usa os primeiros 72 bytes: o que passasse disso não protegeria nada.
const senhaMaxBytes = 72

// senhasComuns são das primeiras que um robô tenta. Só as de 10 ou mais caracteres: as menores já
// caem no mínimo.
var senhasComuns = []string{
	"1234567890", "0123456789", "0987654321", "12345678910", "1234567890a", "1111111111", "0000000000",
	"qwertyuiop", "qwerty1234", "qwerty12345", "1q2w3e4r5t", "1qaz2wsx3edc", "asdfghjkl1", "abcdefghij",
	"abc1234567", "abcd123456", "password12", "password123", "passw0rd123", "iloveyou12", "admin12345",
	"administrador", "senha12345", "senha123456", "senhasenha", "minhasenha", "minhasenha1", "senhaforte",
	"trocar1234", "mudar12345", "meucaderno", "meucaderno1", "meucaderno123", "caderno123",
}

// RegrasSenha vai para a tela do primeiro acesso, que mostra as regras enquanto a pessoa digita.
// Quem decide é conferirSenha.
type RegrasSenha struct {
	Minimo int      `json:"minimo"`
	Comuns []string `json:"comuns"`
}

var regras = RegrasSenha{Minimo: SenhaMinima, Comuns: senhasComuns}

// conferirSenha aplica as regras a uma senha nova; campo diz qual campo do formulário marcar.
func conferirSenha(senha, repetir, campo string) error {
	var msg string
	switch {
	case utf8.RuneCountInString(senha) < SenhaMinima:
		msg = fmt.Sprintf("A senha precisa ter pelo menos %d caracteres.", SenhaMinima)
	case len(senha) > senhaMaxBytes:
		msg = fmt.Sprintf("A senha passou do limite de %d bytes. Use uma mais curta: letras com acento e emojis ocupam mais de um byte.", senhaMaxBytes)
	case senha != repetir:
		msg = "As duas senhas não são iguais."
	case slices.Contains(senhasComuns, strings.ToLower(senha)):
		msg = "Essa senha é muito comum. Escolha outra."
	default:
		return nil
	}
	return &Recusa{Motivo: Invalido, Campo: campo, Msg: msg}
}

func gerarHash(senha string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(senha), bcrypt.DefaultCost)
	return string(hash), err
}

func senhaConfere(hash, senha string) bool {
	return hash != "" && bcrypt.CompareHashAndPassword([]byte(hash), []byte(senha)) == nil
}

// Palavras curtas e sem acento para o código de acesso (64 × 10.000 × 64 combinações).
var palavras = [...]string{
	"LUA", "SOL", "ROSA", "MAR", "RIO", "FLOR", "MEL", "NUVEM", "VENTO", "CHUVA", "NEVE", "TERRA",
	"FOGO", "PEDRA", "FOLHA", "RAIZ", "TRIGO", "MILHO", "UVA", "PERA", "FIGO", "LIMA", "COCO", "CAJU",
	"GATO", "LOBO", "URSO", "PATO", "GALO", "SAPO", "PEIXE", "CORUJA", "ABELHA", "TATU", "ONCA", "ARARA",
	"VELA", "SINO", "CHAVE", "PONTE", "TORRE", "BARCO", "REMO", "MAPA", "LIVRO", "PENA", "TINTA", "CAPA",
	"ESTRELA", "COMETA", "AURORA", "BRISA", "LAGO", "ILHA", "PRAIA", "SERRA", "VALE", "BOSQUE", "CAMPO", "CRAVO",
	"LIRIO", "IRIS", "JASMIM", "ORQUIDEA",
}

// novoCodigo sorteia um código de acesso legível, no formato LUA-4821-ROSA.
func novoCodigo() string {
	return fmt.Sprintf("%s-%04d-%s", palavras[sortear(len(palavras))], sortear(10000), palavras[sortear(len(palavras))])
}

func sortear(n int) int {
	v, err := rand.Int(rand.Reader, big.NewInt(int64(n)))
	if err != nil {
		panic(err) // crypto/rand não falha nos sistemas que o Go suporta
	}
	return int(v.Int64())
}

// codigoConfere compara sem diferenciar maiúsculas nem separadores ("lua 4821 rosa" vale).
func codigoConfere(digitado, codigo string) bool {
	return codigo != "" && subtle.ConstantTimeCompare([]byte(normalizarCodigo(digitado)), []byte(normalizarCodigo(codigo))) == 1
}

func normalizarCodigo(s string) string {
	return strings.Map(func(r rune) rune {
		r = unicode.ToUpper(r)
		if ('A' <= r && r <= 'Z') || ('0' <= r && r <= '9') {
			return r
		}
		return -1
	}, s)
}
