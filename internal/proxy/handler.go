package proxy

import (
	"bytes"
	"fmt"
	"io"
	"net/http"

	"github.com/LucaLucareli/gobalancer/internal/domain"
)

func RequestHandler(strategy domain.LoadBalancerStrategy) http.HandlerFunc {
	return func(responseWriter http.ResponseWriter, request *http.Request) {
		var bodyBytes []byte

    if request.Body != nil {
			var err error
			bodyBytes, err = io.ReadAll(request.Body)
			if err != nil {
				http.Error(responseWriter, "Erro ao ler corpo da requisição", http.StatusInternalServerError)
				return
			}
			_ = request.Body.Close()
		}

		maxRetries := 3
		var lastErr error

		for i := 0; i < maxRetries; i++ {
			targetServer := strategy.Next(request)

			if targetServer == nil {
				http.Error(responseWriter, "Serviço Indisponível - Nenhum servidor saudável disponível", http.StatusServiceUnavailable)
				return
			}

			if bodyBytes != nil {
				request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
			}

			fmt.Printf("Tentativa %d: Redirecionando para %s\n", i+1, targetServer.TargetURL.Host)

			proxyError := false
			targetServer.ReverseProxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, e error) {
				fmt.Printf("Falha no servidor %s: %v\n", targetServer.TargetURL.Host, e)
				targetServer.RecordFailure()
				proxyError = true
				lastErr = e
			}

			targetServer.IncConn()
			targetServer.ReverseProxy.ServeHTTP(responseWriter, request)
			targetServer.DecConn()

			if !proxyError {
				targetServer.RecordSuccess()
				return
			}
		}

		http.Error(responseWriter, fmt.Sprintf("Falha após %d tentativas: %v", maxRetries, lastErr), http.StatusBadGateway)
	}
}
