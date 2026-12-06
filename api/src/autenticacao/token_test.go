package autenticacao

import (
	"api/api/src/config"
	"net/http"
	"testing"

	jwt "github.com/dgrijalva/jwt-go"
)

func TestCriarValidarExtrairToken(t *testing.T) {
	config.SecretKey = []byte("chave-de-teste")
	token, err := CriarToken(42)
	if err != nil {
		t.Fatalf("CriarToken() erro = %v", err)
	}

	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	if err := ValidarToken(req); err != nil {
		t.Fatalf("ValidarToken() erro = %v", err)
	}
	id, err := ExtrairUsuarioID(req)
	if err != nil {
		t.Fatalf("ExtrairUsuarioID() erro = %v", err)
	}
	if id != 42 {
		t.Fatalf("ExtrairUsuarioID() = %d, quero 42", id)
	}
}

func TestValidacoesDeToken(t *testing.T) {
	config.SecretKey = []byte("chave-de-teste")

	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	if err := ValidarToken(req); err == nil {
		t.Fatal("ValidarToken() deveria falhar sem token")
	}
	if _, err := ExtrairUsuarioID(req); err == nil {
		t.Fatal("ExtrairUsuarioID() deveria falhar sem token")
	}

	req.Header.Set("Authorization", "Bearer token-malformado")
	if err := ValidarToken(req); err == nil {
		t.Fatal("ValidarToken() deveria falhar com token malformado")
	}
	if _, err := ExtrairUsuarioID(req); err == nil {
		t.Fatal("ExtrairUsuarioID() deveria falhar com token malformado")
	}
}

func TestExtrairUsuarioIDClaimsInvalidos(t *testing.T) {
	config.SecretKey = []byte("chave-de-teste")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"authorized": true,
		"exp":        4102444800,
		"usuarioId":  "nao-numerico",
	})
	tokenString, err := token.SignedString(config.SecretKey)
	if err != nil {
		t.Fatal(err)
	}

	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer "+tokenString)
	if _, err := ExtrairUsuarioID(req); err == nil {
		t.Fatal("ExtrairUsuarioID() deveria falhar para usuarioId invalido")
	}
}

func TestRetornarChaveDeVerificacaoComMetodoInvalido(t *testing.T) {
	token := jwt.New(jwt.SigningMethodNone)
	token.Header["alg"] = "none"
	if _, err := retornarChaveDeVerificacao(token); err == nil {
		t.Fatal("retornarChaveDeVerificacao() deveria rejeitar metodo nao-HMAC")
	}
}

func TestValidarTokenClaimsNaoMap(t *testing.T) {
	original := parseToken
	parseToken = func(string, jwt.Keyfunc) (*jwt.Token, error) {
		return &jwt.Token{Claims: jwt.StandardClaims{}, Valid: true}, nil
	}
	t.Cleanup(func() { parseToken = original })

	req, _ := http.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("Authorization", "Bearer token-valido")
	if err := ValidarToken(req); err == nil {
		t.Fatal("ValidarToken() deveria rejeitar claims nao-MapClaims")
	}
	if _, err := ExtrairUsuarioID(req); err == nil {
		t.Fatal("ExtrairUsuarioID() deveria rejeitar claims nao-MapClaims")
	}
}
