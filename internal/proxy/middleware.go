package proxy

import (
	"log"
	"net/http"
	"time"
)

type ResponseWriterWrapper struct {
	http.ResponseWriter
	StatusCode int
}

func (rw *ResponseWriterWrapper) WriteHeader(code int) {
	rw.StatusCode = code
	rw.ResponseWriter.WriteHeader(code)
}

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		wrapper := &ResponseWriterWrapper{ResponseWriter: w, StatusCode: http.StatusOK}
		
		next.ServeHTTP(wrapper, r)
		
		log.Printf(
			"[%s] %s %s | Status: %d | Latency: %v",
			r.Method,
			r.Host,
			r.URL.Path,
			wrapper.StatusCode,
			time.Since(start),
		)
	})
}
