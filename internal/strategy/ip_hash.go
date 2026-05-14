package strategy

import (
	"hash/fnv"
	"net"
	"net/http"

	"github.com/LucaLucareli/gobalancer/internal/domain"
)

type IPHashStrategy struct {
	servers []*domain.ServerDestination
}

func NewIPHashStrategy(servers []*domain.ServerDestination) *IPHashStrategy {
	return &IPHashStrategy{
		servers: servers,
	}
}

func (s *IPHashStrategy) Next(r *http.Request) *domain.ServerDestination {
	if len(s.servers) == 0 {
		return nil
	}

	var aliveServers []*domain.ServerDestination
	for _, s := range s.servers {
		if s.IsAlive() {
			aliveServers = append(aliveServers, s)
		}
	}

	if len(aliveServers) == 0 {
		return nil
	}

	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		ip = r.RemoteAddr
  }

	h := fnv.New32a()
	h.Write([]byte(ip))
	index := h.Sum32() % uint32(len(aliveServers))

	return aliveServers[index]
}

