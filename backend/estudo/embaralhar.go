package estudo

import (
	"database/sql"
	"encoding/json"
	"math/rand/v2"
)

// As alternativas de uma múltipla escolha aparecem numa ordem sorteada, e a cada resposta a
// certa muda de posição: a pessoa lê e entende em vez de decorar a letra. A coluna "ordem" guarda
// a permutação (ordem[i] = índice em "opcoes" da alternativa mostrada na posição i).

// aplicarOrdem põe as alternativas na ordem guardada e acerta Correta para a posição na tela.
// Ordem vazia ou que não bate com as alternativas vale como a ordem gravada.
func (c *Card) aplicarOrdem(texto string) {
	c.corretaOriginal = c.Correta
	var ordem []int
	if json.Unmarshal([]byte(texto), &ordem) != nil || !permutacao(ordem, len(c.Opcoes)) {
		return
	}
	opcoes := make([]string, len(ordem))
	for i, o := range ordem {
		opcoes[i] = c.Opcoes[o]
		if o == c.corretaOriginal {
			c.Correta = i
		}
	}
	c.Opcoes = opcoes
}

// ordemInicial sorteia a ordem de um card novo, com a certa em qualquer posição.
func ordemInicial(c CardNovo) sql.NullString {
	return sortearOrdem(c.Tipo, len(c.Opcoes), c.Correta, -1)
}

// proximaOrdem sorteia a ordem da próxima vez que o card aparecer, com a certa fora da posição atual.
func (c *Card) proximaOrdem() sql.NullString {
	return sortearOrdem(c.Tipo, len(c.Opcoes), c.corretaOriginal, c.Correta)
}

// sortearOrdem devolve uma permutação sem a certa na posição evitar (-1: sem restrição). Só a
// múltipla escolha tem ordem; os outros tipos ficam com nulo.
func sortearOrdem(tipo string, n, correta, evitar int) sql.NullString {
	if tipo != "multipla" || n < 2 {
		return sql.NullString{}
	}
	for {
		ordem := rand.Perm(n)
		if evitar < 0 || ordem[evitar] != correta {
			b, _ := json.Marshal(ordem)
			return sql.NullString{String: string(b), Valid: true}
		}
	}
}

func permutacao(ordem []int, n int) bool {
	if len(ordem) != n {
		return false
	}
	visto := make([]bool, n)
	for _, o := range ordem {
		if o < 0 || o >= n || visto[o] {
			return false
		}
		visto[o] = true
	}
	return true
}
