package main

import (
	"api/api/src/config"
	"errors"
	"net/http"
	"testing"

	"github.com/gorilla/mux"
)

func TestExecutar(t *testing.T) {
	originalConfig := carregarConfig
	originalRouter := gerarRouter
	originalServidor := ouvirServidor
	t.Cleanup(func() {
		carregarConfig = originalConfig
		gerarRouter = originalRouter
		ouvirServidor = originalServidor
	})

	carregarConfig = func() { config.Porta = 5001 }
	gerarRouter = func() *mux.Router { return mux.NewRouter() }
	ouvirServidor = func(endereco string, handler http.Handler) error {
		if endereco != ":5001" {
			t.Fatalf("endereco = %q", endereco)
		}
		if handler == nil {
			t.Fatal("handler nil")
		}
		return nil
	}

	if err := executar(); err != nil {
		t.Fatalf("executar() erro = %v", err)
	}
}

func TestExecutarErro(t *testing.T) {
	originalConfig := carregarConfig
	originalRouter := gerarRouter
	originalServidor := ouvirServidor
	t.Cleanup(func() {
		carregarConfig = originalConfig
		gerarRouter = originalRouter
		ouvirServidor = originalServidor
	})

	carregarConfig = func() { config.Porta = 5001 }
	gerarRouter = func() *mux.Router { return mux.NewRouter() }
	ouvirServidor = func(string, http.Handler) error { return errors.New("server") }
	if err := executar(); err == nil {
		t.Fatal("executar() deveria retornar erro")
	}
}

func TestMain(t *testing.T) {
	original := executarAplicacao
	executarAplicacao = func() error { return nil }
	t.Cleanup(func() { executarAplicacao = original })
	main()
}

func TestMainComErro(t *testing.T) {
	originalExecutar := executarAplicacao
	originalFatal := logFatal
	t.Cleanup(func() {
		executarAplicacao = originalExecutar
		logFatal = originalFatal
	})

	executarAplicacao = func() error { return errors.New("falha ao iniciar") }
	logFatal = func(...interface{}) {}
	main()
}
