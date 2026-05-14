package proxy

import (
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(1, 2)
	ip := "127.0.0.1"

	if !rl.Allow(ip) {
		t.Error("Deveria permitir primeiro request")
	}
	if !rl.Allow(ip) {
		t.Error("Deveria permitir segundo request (burst)")
	}
	if rl.Allow(ip) {
		t.Error("Não deveria permitir terceiro request imediato")
	}

	time.Sleep(1100 * time.Millisecond)
	if !rl.Allow(ip) {
		t.Error("Deveria permitir request após recarregar")
	}
}
