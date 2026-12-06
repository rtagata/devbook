package seguranca

import "testing"

func TestHash(t *testing.T) {
	hash, err := Hash("senha")
	if err != nil {
		t.Fatalf("Hash() erro = %v", err)
	}
	if len(hash) == 0 {
		t.Fatal("Hash() retornou hash vazio")
	}
	if err := VerificarSenha(string(hash), "senha"); err != nil {
		t.Fatalf("VerificarSenha() erro = %v", err)
	}
	if err := VerificarSenha(string(hash), "senha-incorreta"); err == nil {
		t.Fatal("VerificarSenha() deveria rejeitar senha incorreta")
	}
}
