package modelos

import "testing"

func TestPublicacaoPreparar(t *testing.T) {
	t.Run("valida e formata", func(t *testing.T) {
		publicacao := Publicacao{Titulo: "  Titulo  ", Conteudo: "  Conteudo  "}
		if err := publicacao.Preparar(); err != nil {
			t.Fatalf("Preparar() erro = %v", err)
		}
		if publicacao.Titulo != "Titulo" || publicacao.Conteudo != "Conteudo" {
			t.Fatalf("formatacao incorreta: %+v", publicacao)
		}
	})

	testes := []Publicacao{
		{Conteudo: "conteudo"},
		{Titulo: "titulo"},
	}
	for i, publicacao := range testes {
		if err := publicacao.Preparar(); err == nil {
			t.Fatalf("caso %d deveria falhar", i)
		}
	}
}
