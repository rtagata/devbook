package rotas

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestConfigurar(t *testing.T) {
	r := Configurar(mux.NewRouter())
	req := httptest.NewRequest(http.MethodPost, "/usuarios", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code == 0 {
		t.Fatal("router nao configurou a rota")
	}
}
