package router

import "testing"

func TestGerar(t *testing.T) {
	r := Gerar()
	if r == nil {
		t.Fatal("Gerar() retornou nil")
	}
}
