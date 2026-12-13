package acesso

import (
	"sync"
	"time"
)

const (
	maxTentativas = 5
	pausa         = 15 * time.Minute
)

// tentativas conta, só em memória, as senhas erradas seguidas de cada IP.
type tentativas struct {
	mu    sync.Mutex
	porIP map[string]*erros
}

type erros struct {
	n      int
	ultimo time.Time // erros mais velhos que a pausa são esquecidos
	ate    time.Time // fim da pausa
}

// espera devolve quanto falta da pausa do IP (zero: pode tentar).
func (t *tentativas) espera(ip string) time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	if e := t.porIP[ip]; e != nil {
		return max(0, e.ate.Sub(agora()))
	}
	return 0
}

// errou conta mais um erro do IP e devolve quantas tentativas restam; zero quer dizer que a pausa começou.
func (t *tentativas) errou(ip string) int {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.esquecerVelhos()
	e := t.porIP[ip]
	if e == nil {
		e = &erros{}
		t.porIP[ip] = e
	}
	e.n++
	e.ultimo = agora()
	if e.n < maxTentativas {
		return maxTentativas - e.n
	}
	e.n, e.ate = 0, agora().Add(pausa)
	return 0
}

func (t *tentativas) acertou(ip string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.porIP, ip)
}

// esquecerVelhos tira os IPs sem erro nem pausa recentes, para o mapa não crescer sem fim.
func (t *tentativas) esquecerVelhos() {
	limite := agora().Add(-pausa)
	for ip, e := range t.porIP {
		if e.ultimo.Before(limite) && !e.ate.After(agora()) {
			delete(t.porIP, ip)
		}
	}
}
