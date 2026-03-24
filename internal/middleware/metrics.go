package middleware

import (
	"net/http"

	"github.com/codefuentes/credit-service/internal/observability"
)

func Metrics(metrics *observability.Metrics) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			metrics.IncRequests()
			next.ServeHTTP(w, r)
		})
	}
}
