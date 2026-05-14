package strategy

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/LucaLucareli/gobalancer/internal/domain"
)

func createMockServers(count int) []*domain.ServerDestination {
	servers := make([]*domain.ServerDestination, count)
	for i := 0; i < count; i++ {
		u, _ := url.Parse("http://localhost:8080")
		servers[i] = &domain.ServerDestination{
			TargetURL: u,
			Weight:    1,
		}
		servers[i].SetAlive(true)
	}
	return servers
}

func TestRoundRobin(t *testing.T) {
	servers := createMockServers(3)
	rr := NewRoundRobin(servers)
	req, _ := http.NewRequest("GET", "/", nil)

	if rr.Next(req) != servers[0] {
		t.Error("Esperado servidor 0")
	}
	if rr.Next(req) != servers[1] {
		t.Error("Esperado servidor 1")
	}
	if rr.Next(req) != servers[2] {
		t.Error("Esperado servidor 2")
	}
	if rr.Next(req) != servers[0] {
		t.Error("Esperado servidor 0 (volta)")
	}
}

func TestLeastConnections(t *testing.T) {
	servers := createMockServers(3)
	lc := NewLeastConnections(servers)
	req, _ := http.NewRequest("GET", "/", nil)

	servers[0].IncConn()
	servers[0].IncConn()
  servers[1].IncConn()

	if lc.Next(req) != servers[2] {
		t.Error("LeastConnections deveria escolher servidor com 0 conexões")
	}

	servers[2].IncConn()
	if lc.Next(req) != servers[1] {
		t.Error("LeastConnections deveria escolher servidor com 1 conexão")
	}
}

func TestIPHash(t *testing.T) {
	servers := createMockServers(3)
	ih := NewIPHashStrategy(servers)

	req1, _ := http.NewRequest("GET", "/", nil)
	req1.RemoteAddr = "1.2.3.4:1234"

	req2, _ := http.NewRequest("GET", "/", nil)
	req2.RemoteAddr = "1.2.3.4:5678" 

	s1 := ih.Next(req1)
	s2 := ih.Next(req2)

	if s1 != s2 {
		t.Error("IPHash deveria retornar o mesmo servidor para o mesmo IP")
	}
}
