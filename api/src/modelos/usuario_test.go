package modelos

import (
	"strings"
	"testing"
)

func TestUsuarioPreparar(t *testing.T) {
	t.Run("cadastro valido", func(t *testing.T) {
		usuario := Usuario{Nome: "  Ana  ", Nick: " ana ", Email: " ana@example.com ", Senha: "123456"}
		if err := usuario.Preparar("cadastro"); err != nil {
			t.Fatalf("Preparar() erro = %v", err)
		}
		if usuario.Nome != "Ana" || usuario.Nick != "ana" || usuario.Email != "ana@example.com" {
			t.Fatalf("formatacao incorreta: %+v", usuario)
		}
		if usuario.Senha == "" || usuario.Senha == "123456" {
			t.Fatal("senha nao foi criptografada")
		}
	})

	testes := []struct {
		nome    string
		usuario Usuario
		etapa   string
	}{
		{"nome vazio", Usuario{Nick: "ana", Email: "ana@example.com", Senha: "123"}, "cadastro"},
		{"nick vazio", Usuario{Nome: "Ana", Email: "ana@example.com", Senha: "123"}, "cadastro"},
		{"email vazio", Usuario{Nome: "Ana", Nick: "ana", Senha: "123"}, "cadastro"},
		{"email invalido", Usuario{Nome: "Ana", Nick: "ana", Email: "email-invalido", Senha: "123"}, "cadastro"},
		{"senha vazia", Usuario{Nome: "Ana", Nick: "ana", Email: "ana@example.com", Senha: "  "}, "cadastro"},
	}

	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			if err := tt.usuario.Preparar(tt.etapa); err == nil {
				t.Fatal("Preparar() deveria retornar erro")
			}
		})
	}

	t.Run("edicao nao altera senha", func(t *testing.T) {
		usuario := Usuario{Nome: "Ana", Nick: "ana", Email: "ana@example.com", Senha: "texto-inalterado"}
		if err := usuario.Preparar("edicao"); err != nil {
			t.Fatalf("Preparar() erro = %v", err)
		}
		if usuario.Senha != "texto-inalterado" {
			t.Fatalf("Senha foi alterada: %q", usuario.Senha)
		}
	})

	t.Run("hash retorna erro para entrada excessivamente longa", func(t *testing.T) {
		usuario := Usuario{Nome: "Ana", Nick: "ana", Email: "ana@example.com", Senha: strings.Repeat("x", 73)}
		if err := usuario.Preparar("cadastro"); err == nil {
			t.Fatal("Preparar() deveria retornar erro do bcrypt")
		}
	})
}
