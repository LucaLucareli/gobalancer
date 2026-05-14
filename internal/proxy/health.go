package proxy

import (
	"log"
	"net"
	"time"

	"github.com/LucaLucareli/gobalancer/internal/domain"
)

func StartHealthCheck(servers []*domain.ServerDestination, interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for {
			select {
			case <-ticker.C:
				checkServers(servers)
			}
		}
	}()
}

func checkServers(servers []*domain.ServerDestination) {
	for _, server := range servers {
		alive := isAlive(server)
		server.SetAlive(alive)
		if !alive {
			log.Printf("Servidor %s está FORA de operação", server.TargetURL.Host)
		}
	}
}

func isAlive(server *domain.ServerDestination) bool {
	timeout := 2 * time.Second
	conn, err := net.DialTimeout("tcp", server.TargetURL.Host, timeout)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}
