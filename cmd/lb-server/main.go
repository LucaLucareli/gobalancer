package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/signal"
	"syscall"

	"time"

	"github.com/LucaLucareli/gobalancer/internal/domain"
	"github.com/LucaLucareli/gobalancer/internal/proxy"
	"github.com/LucaLucareli/gobalancer/internal/strategy"
)

func main() {
	targetURLs := []string{
		"http://localhost:8081",
		"http://localhost:8082",
		"http://localhost:8083",
	}

	var servers []*domain.ServerDestination

	for i, urlString := range targetURLs {
		parsedURL, err := url.Parse(urlString)
		if err != nil {
			fmt.Printf("Erro ao processar URL %s: %v\n", urlString, err)
			continue
		}

		reverseProxy := httputil.NewSingleHostReverseProxy(parsedURL)

		reverseProxy.Transport = &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   5 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          100,
			IdleConnTimeout:       90 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		}

		serverDest := &domain.ServerDestination{
			TargetURL:    parsedURL,
			ReverseProxy: reverseProxy,
			Weight:       i + 1,
    }
		serverDest.SetAlive(true)
		servers = append(servers, serverDest)
	}

	proxy.StartHealthCheck(servers, 10*time.Second)

	// Estratégia: Você pode escolher entre RoundRobin, LeastConnections, IPHash
	lbStrategy := strategy.NewRoundRobin(servers)
	// lbStrategy := strategy.NewLeastConnections(servers)
	// lbStrategy := strategy.NewIPHashStrategy(servers)

	// Configuração do Rate Limiter: 10 requisições por segundo, com burst de 20
	limiter := proxy.NewRateLimiter(10, 20)

	loadBalancerHandler := proxy.RequestHandler(lbStrategy)

	finalHandler := proxy.LoggingMiddleware(proxy.RateLimitMiddleware(limiter)(loadBalancerHandler))

	portaLoadBalancer := ":8080"
	server := &http.Server{
		Addr:    portaLoadBalancer,
		Handler: finalHandler,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	go func() {
		fmt.Printf("Load Balancer rodando na porta %s\n", portaLoadBalancer)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Printf("Erro crítico no servidor: %v\n", err)
			os.Exit(1)
		}
	}()

	<-stop
	fmt.Println("\nDesligando Load Balancer...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		fmt.Printf("Erro ao desligar servidor: %v\n", err)
	}

	fmt.Println("Load Balancer encerrado com sucesso.")
}
