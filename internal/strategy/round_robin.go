package strategy

import (
	"net/http"
	"sync/atomic"

	"github.com/LucaLucareli/gobalancer/internal/domain"
)

type RoundRobin struct {
  servers []*domain.ServerDestination
  requestCounter uint64
}

func NewRoundRobin(servers []*domain.ServerDestination) *RoundRobin {
  return &RoundRobin{
    servers: servers,
    requestCounter: 0,
  }
}

func (rr *RoundRobin) Next(r *http.Request) *domain.ServerDestination {
	if len(rr.servers) == 0 {
		return nil
	}

	for i := 0; i < len(rr.servers); i++ {
		currentCount := atomic.AddUint64(&rr.requestCounter, 1)
		serverIndex := (currentCount - 1) % uint64(len(rr.servers))
		server := rr.servers[serverIndex]

		if server.IsAlive() {
			return server
		}
	}

	return nil
}
