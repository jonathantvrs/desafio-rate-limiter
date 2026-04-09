package middleware

import (
	"net"
	"net/http"
	"time"

	"github.com/jonathantvrs/desafio-rate-limiter/internal/limiter"
)

type Config struct {
	IPLimit           int
	DefaultTokenLimit int
	CustomTokenLimits map[string]int
	BlockDuration     time.Duration
}

func RateLimiterMiddleware(rl *limiter.RateLimiter, cfg Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := r.Header.Get("API_KEY")
			ip, _, _ := net.SplitHostPort(r.RemoteAddr)
			if ip == "" {
				ip = r.RemoteAddr
			}

			var key string
			var limit int

			if token != "" {
				key = "token:" + token
				if customLimit, exists := cfg.CustomTokenLimits[token]; exists {
					limit = customLimit
				} else {
					limit = cfg.DefaultTokenLimit
				}
			} else {
				key = "ip:" + ip
				limit = cfg.IPLimit
			}

			allowed, err := rl.Allow(r.Context(), key, limit, cfg.BlockDuration)
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			if !allowed {
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte("you have reached the maximum number of requests or actions allowed within a certain time frame"))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
