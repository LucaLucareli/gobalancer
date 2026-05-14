package domain

import (
	"testing"
	"time"
)

func TestServerDestination_HealthAndCircuitBreaker(t *testing.T) {
	server := &ServerDestination{
		alive: true,
	}

	if !server.IsAlive() {
		t.Error("Esperado servidor vivo inicialmente")
	}

	for i := 0; i < 4; i++ {
		server.RecordFailure()
		if !server.IsAlive() {
			t.Errorf("Servidor não deveria estar morto ainda na falha %d", i+1)
		}
	}

	server.RecordFailure()
	if server.IsAlive() {
		t.Error("Circuito deveria estar aberto após 5 falhas")
	}

	server.RecordSuccess()
	if !server.IsAlive() {
		t.Error("RecordSuccess deveria fechar o circuito e marcar como vivo")
	}
	if server.failureCount != 0 {
		t.Error("failureCount deveria ser 0")
	}
}

func TestServerDestination_HalfOpen(t *testing.T) {
	server := &ServerDestination{
		alive: true,
	}

	server.mux.Lock()
	server.circuitOpen = true
	server.openUntil = time.Now().Add(-1 * time.Second)
  server.mux.Unlock()

	if !server.IsAlive() {
		t.Error("Deveria retornar true (Half-Open) após o timeout do circuito expirar")
	}
}

func TestServerDestination_Connections(t *testing.T) {
	server := &ServerDestination{}

	server.IncConn()
	if server.GetConn() != 1 {
		t.Errorf("Esperado 1 conexão, obtido %d", server.GetConn())
	}

	server.IncConn()
	server.DecConn()
	if server.GetConn() != 1 {
		t.Errorf("Esperado 1 conexão após dec, obtido %d", server.GetConn())
	}
}
