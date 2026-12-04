package api

// Preparo em segundo plano: quando você adiciona tópicos de uma trilha, a IA escreve a aula
// e as primeiras perguntas de cada um sem você precisar abrir os tópicos. As perguntas já
// entram na pilha de revisão.

import (
	"context"
	"database/sql"
	"log"
	"os"
	"sync"
	"time"

	"meucaderno/backend/estudo"
)

// maxPreparosJuntos limita quantos pedidos à IA rodam ao mesmo tempo: uma trilha de 8 tópicos
// não dispara 8 chamadas de uma vez (o que esbarraria no limite de uso da API).
const maxPreparosJuntos = 3

// preparo guarda quais tópicos estão sendo preparados agora. Handlers e goroutines do
// preparo o usam ao mesmo tempo, daí o mutex.
type preparo struct {
	mu    sync.Mutex
	ids   map[int64]bool
	vagas chan struct{} // semáforo: no máximo maxPreparosJuntos pedidos à IA
}

// marcar diz se conseguiu marcar o tópico; false se ele já estava sendo preparado.
func (p *preparo) marcar(id int64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ids[id] {
		return false
	}
	p.ids[id] = true
	return true
}

func (p *preparo) desmarcar(id int64) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.ids, id)
}

func (p *preparo) tem(id int64) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.ids[id]
}

// prepararTopicos dispara uma goroutine por tópico e volta na hora. Cada goroutine espera uma
// vaga, pede a aula à IA e grava tudo. Se falhar (sem internet, por exemplo), o tópico fica com
// o selo "novo" e clicar nele tenta de novo.
func (s *Servidor) prepararTopicos(ids []int64) {
	for _, id := range ids {
		if !s.preparo.marcar(id) {
			continue
		}
		go func() {
			defer s.preparo.desmarcar(id)
			s.preparo.vagas <- struct{}{} // espera uma vaga
			defer func() { <-s.preparo.vagas }()

			// O contexto da requisição já terminou; o prazo evita que uma chamada travada
			// segure a vaga para sempre.
			ctx, cancelar := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancelar()
			if _, err := s.aulaECards(ctx, "", id); err != nil {
				log.Printf("preparando o tópico %d: %v", id, err)
			}
		}()
	}
}

// prepararPendentes prepara os tópicos de trilha que ficaram sem aula (o preparo falhou ou o
// app fechou no meio). Roda quando o app abre; sem a chave da API não prepara nada.
func (s *Servidor) prepararPendentes() {
	var ids []int64
	err := s.banco.Transacao(func(tx *sql.Tx) (err error) {
		ids, err = estudo.TopicosSemAula(tx)
		return err
	})
	if err != nil {
		log.Printf("procurando tópicos sem perguntas: %v", err)
		return
	}
	if len(ids) > 0 && os.Getenv("ANTHROPIC_API_KEY") != "" {
		log.Printf("preparando %d tópicos de trilha em segundo plano", len(ids))
		s.prepararTopicos(ids)
	}
}
