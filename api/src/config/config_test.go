package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCarregar(t *testing.T) {
	diretorioOriginal, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	diretorioTemporario := t.TempDir()
	if err := os.WriteFile(filepath.Join(diretorioTemporario, ".env"), []byte(
		"API_PORT=8081\nDB_USUARIO=root\nDB_SENHA=secret\nDB_NOME=devbook\nSECRET_KEY=chave\n",
	), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(diretorioTemporario); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(diretorioOriginal) })

	Carregar()
	if Porta != 8081 {
		t.Fatalf("Porta = %d", Porta)
	}
	if string(SecretKey) != "chave" {
		t.Fatalf("SecretKey = %q", SecretKey)
	}
	if StringConexaoBanco == "" {
		t.Fatal("StringConexaoBanco vazia")
	}
}

func TestCarregarSemEnv(t *testing.T) {
	diretorioOriginal, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	diretorioTemporario := t.TempDir()
	if err := os.Chdir(diretorioTemporario); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(diretorioOriginal) })

	t.Setenv("API_PORT", "invalida")
	Carregar()
	if Porta != 9000 {
		t.Fatalf("Porta = %d, quero fallback 9000", Porta)
	}
}
