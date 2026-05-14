package strategy

import (
	"math"
	"net/http"

	"github.com/LucaLucareli/gobalancer/internal/domain"
)

type LeastConnections struct {
	servers []*domain.ServerDestination
}

func NewLeastConnections(servers []*domain.ServerDestination) *LeastConnections {
	return &LeastConnections{
		servers: servers,
	}
}

func (lc *LeastConnections) Next(r *http.Request) *domain.ServerDestination {
	if len(lc.servers) == 0 {
		return nil
	}

	var bestServer *domain.ServerDestination
	minConnections := int64(math.MaxInt64)

	for _, server := range lc.servers {
		if server.IsAlive() {
			connections := server.GetConn()
			if connections < minConnections {
				minConnections = connections
				bestServer = server
			}
		}
	}

	return bestServer
}
