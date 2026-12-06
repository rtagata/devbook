package middlewares

import (
	"api/api/src/config"
	"net/http"
	"net/http/httptest"
	"testing"

	jwt "github.com/dgrijalva/jwt-go"
)

func TestLogger(t *testing.T) {
	chamou := false
	handler := Logger(func(w http.ResponseWriter, r *http.Request) {
		chamou = true
		w.WriteHeader(http.StatusNoContent)
	})
	req := httptest.NewRequest(http.MethodGet, "/usuarios", nil)
	rec := httptest.NewRecorder()
	handler(rec, req)
	if !chamou || rec.Code != http.StatusNoContent {
		t.Fatalf("Logger() chamou=%v status=%d", chamou, rec.Code)
	}
}

func TestAutenticar(t *testing.T) {
	config.SecretKey = []byte("chave-de-teste")

	t.Run("token valido", func(t *testing.T) {
		token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"authorized": true,
			"exp":        4102444800,
			"usuarioId":  1,
		})
		tokenString, _ := token.SignedString(config.SecretKey)
		req := httptest.NewRequest(http.MethodGet, "/usuarios", nil)
		req.Header.Set("Authorization", "Bearer "+tokenString)
		rec := httptest.NewRecorder()
		chamou := false
		Autenticar(func(w http.ResponseWriter, r *http.Request) {
			chamou = true
			w.WriteHeader(http.StatusOK)
		})(rec, req)
		if !chamou || rec.Code != http.StatusOK {
			t.Fatalf("chamou=%v status=%d", chamou, rec.Code)
		}
	})

	t.Run("token invalido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/usuarios", nil)
		rec := httptest.NewRecorder()
		chamou := false
		Autenticar(func(w http.ResponseWriter, r *http.Request) {
			chamou = true
		})(rec, req)
		if chamou {
			t.Fatal("rota foi executada com token invalido")
		}
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}
	})
}
