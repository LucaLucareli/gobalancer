package domain

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"sync/atomic"
	"time"
)

type LoadBalancerStrategy interface {
	Next(r *http.Request) *ServerDestination
}

type ServerDestination struct {
	TargetURL    *url.URL
	alive        bool
	mux          sync.RWMutex
	ReverseProxy *httputil.ReverseProxy

	failureCount  int
	lastFailure   time.Time
	circuitOpen   bool
	openUntil     time.Time

	activeConnections int64
	Weight            int
}

func (server *ServerDestination) IncConn() {
	atomic.AddInt64(&server.activeConnections, 1)
}

func (server *ServerDestination) DecConn() {
	atomic.AddInt64(&server.activeConnections, -1)
}

func (server *ServerDestination) GetConn() int64 {
	return atomic.LoadInt64(&server.activeConnections)
}

func (server *ServerDestination) SetAlive(alive bool) {
	server.mux.Lock()
	defer server.mux.Unlock()
	server.alive = alive
	if alive {
		server.failureCount = 0
		server.circuitOpen = false
	}
}

func (server *ServerDestination) RecordFailure() {
	server.mux.Lock()
	defer server.mux.Unlock()
	server.failureCount++
	server.lastFailure = time.Now()
	
	if server.failureCount >= 5 {
		server.circuitOpen = true
		server.openUntil = time.Now().Add(10 * time.Second)
		server.alive = false
  }
}

func (server *ServerDestination) RecordSuccess() {
	server.mux.Lock()
	defer server.mux.Unlock()
	server.failureCount = 0
	server.circuitOpen = false
	server.alive = true
}

func (server *ServerDestination) IsAlive() bool {
	server.mux.RLock()
	defer server.mux.RUnlock()
	
	if server.circuitOpen {
		if time.Now().After(server.openUntil) {
			return true 
		}
		return false
	}
	
	return server.alive
}
