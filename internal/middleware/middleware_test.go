package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/jonathantvrs/desafio-rate-limiter/internal/limiter"
)

func TestRateLimiterMiddleware_PrecedenceAndBlock(t *testing.T) {
	memStorage := limiter.NewMemoryStorage()
	rl := limiter.NewRateLimiter(memStorage)

	cfg := Config{
		IPLimit:           2,
		DefaultTokenLimit: 5,
		BlockDuration:     1 * time.Minute,
	}

	handler := RateLimiterMiddleware(rl, cfg)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Teste 1: Limite por IP (Limite de 2)
	reqIP := httptest.NewRequest("GET", "/", nil)
	reqIP.RemoteAddr = "192.168.1.1:1234"

	for i := 1; i <= 3; i++ {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, reqIP)

		if i <= 2 && rr.Code != http.StatusOK {
			t.Errorf("IP Request %d failed: expected 200, got %d", i, rr.Code)
		}
		if i == 3 && rr.Code != http.StatusTooManyRequests {
			t.Errorf("IP Request 3 should be blocked: expected 429, got %d", rr.Code)
		}
	}

	// Teste 2: Precedência do Token sobre o IP
	// O IP acima está bloqueado. Vamos usar o MESMO IP, mas enviar um Token.
	// O limite do token é 5. A requisição deve passar, ignorando o IP bloqueado.
	reqToken := httptest.NewRequest("GET", "/", nil)
	reqToken.RemoteAddr = "192.168.1.1:1234"
	reqToken.Header.Set("API_KEY", "my-valid-token")

	for i := 1; i <= 6; i++ {
		rr := httptest.NewRecorder()
		handler.ServeHTTP(rr, reqToken)

		if i <= 5 && rr.Code != http.StatusOK {
			t.Errorf("Token Request %d failed: expected 200, got %d (Token should override IP!)", i, rr.Code)
		}
		if i == 6 && rr.Code != http.StatusTooManyRequests {
			t.Errorf("Token Request 6 should be blocked: expected 429, got %d", rr.Code)
			expectedBody := "you have reached the maximum number of requests or actions allowed within a certain time frame"
			if rr.Body.String() != expectedBody {
				t.Errorf("Unexpected body message: got %s", rr.Body.String())
			}
		}
	}
}
