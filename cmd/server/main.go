package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/jonathantvrs/desafio-rate-limiter/configs"
	"github.com/jonathantvrs/desafio-rate-limiter/internal/limiter"
	"github.com/jonathantvrs/desafio-rate-limiter/internal/middleware"
)

func main() {
	cfg := configs.LoadConfig()

	redisStorage := limiter.NewRedisStorage(cfg.RedisHost, cfg.RedisPassword, cfg.RedisDB)

	rateLimiter := limiter.NewRateLimiter(redisStorage)

	mwConfig := middleware.Config{
		IPLimit:           cfg.IPLimit,
		DefaultTokenLimit: cfg.DefaultTokenLimit,
		CustomTokenLimits: cfg.CustomTokenLimits,
		BlockDuration:     cfg.BlockTime,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Request successful!\n"))
	})

	wrappedMux := middleware.RateLimiterMiddleware(rateLimiter, mwConfig)(mux)

	fmt.Printf("Server running on port %s...\n", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, wrappedMux))
}
