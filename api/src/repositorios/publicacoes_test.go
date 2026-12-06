package repositorios

import (
	"api/api/src/modelos"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func novoMockPublicacoes(t *testing.T) (sqlmock.Sqlmock, *Publicacoes) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return mock, NovoRepositorioDePublicacoes(db)
}

func TestRepositorioPublicacoesCriar(t *testing.T) {
	mock, repo := novoMockPublicacoes(t)
	publicacao := modelos.Publicacao{Titulo: "Titulo", Conteudo: "Conteudo", AutorID: 7}

	mock.ExpectPrepare(regexp.QuoteMeta("INSERT INTO publicacoes")).ExpectExec().
		WithArgs(publicacao.Titulo, publicacao.Conteudo, publicacao.AutorID).
		WillReturnResult(sqlmock.NewResult(12, 1))

	id, err := repo.Criar(publicacao)
	if err != nil || id != 12 {
		t.Fatalf("Criar() = %d, %v", id, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestRepositorioPublicacoesCriarErros(t *testing.T) {
	t.Run("prepare", func(t *testing.T) {
		mock, repo := novoMockPublicacoes(t)
		mock.ExpectPrepare("INSERT INTO publicacoes").WillReturnError(errors.New("prepare"))
		if _, err := repo.Criar(modelos.Publicacao{}); err == nil {
			t.Fatal("Criar() deveria falhar")
		}
	})

	t.Run("exec", func(t *testing.T) {
		mock, repo := novoMockPublicacoes(t)
		mock.ExpectPrepare("INSERT INTO publicacoes").ExpectExec().WillReturnError(errors.New("exec"))
		if _, err := repo.Criar(modelos.Publicacao{}); err == nil {
			t.Fatal("Criar() deveria falhar")
		}
	})

	t.Run("last insert id", func(t *testing.T) {
		mock, repo := novoMockPublicacoes(t)
		mock.ExpectPrepare("INSERT INTO publicacoes").ExpectExec().
			WillReturnResult(sqlmock.NewErrorResult(errors.New("last insert")))
		if _, err := repo.Criar(modelos.Publicacao{}); err == nil {
			t.Fatal("Criar() deveria falhar")
		}
	})
}

func TestRepositorioPublicacoesBuscarPorID(t *testing.T) {
	mock, repo := novoMockPublicacoes(t)
	agora := time.Now()
	rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
		AddRow(3, "Titulo", "Conteudo", 7, 2, agora, "ana")
	mock.ExpectQuery("SELECT p.*").WithArgs(uint64(3)).WillReturnRows(rows)

	publicacao, err := repo.BuscarPorID(3)
	if err != nil || publicacao.ID != 3 || publicacao.AutorNick != "ana" {
		t.Fatalf("BuscarPorID() = %+v, %v", publicacao, err)
	}

	t.Run("query erro", func(t *testing.T) {
		mock, repo := novoMockPublicacoes(t)
		mock.ExpectQuery("SELECT p.*").WillReturnError(errors.New("query"))
		if _, err := repo.BuscarPorID(1); err == nil {
			t.Fatal("BuscarPorID() deveria falhar")
		}
	})

	t.Run("scan erro", func(t *testing.T) {
		mock, repo := novoMockPublicacoes(t)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow("invalido", "Titulo", "Conteudo", 7, 2, agora, "ana")
		mock.ExpectQuery("SELECT p.*").WillReturnRows(rows)
		if _, err := repo.BuscarPorID(1); err == nil {
			t.Fatal("BuscarPorID() deveria falhar")
		}
	})
}

func TestRepositorioPublicacoesBuscar(t *testing.T) {
	mock, repo := novoMockPublicacoes(t)
	agora := time.Now()
	rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
		AddRow(1, "A", "AA", 7, 0, agora, "ana")
	mock.ExpectQuery("SELECT DISTINCT p.*").WithArgs(uint64(7), uint64(7)).WillReturnRows(rows)

	publicacoes, err := repo.Buscar(7)
	if err != nil || len(publicacoes) != 1 {
		t.Fatalf("Buscar() = %+v, %v", publicacoes, err)
	}
}

func TestRepositorioPublicacoesEscreverErros(t *testing.T) {
	testes := []struct {
		nome string
		fn   func(*Publicacoes) error
		sql  string
	}{
		{"atualizar", func(r *Publicacoes) error { return r.Atualizar(1, modelos.Publicacao{Titulo: "A", Conteudo: "B"}) }, "UPDATE publicacoes"},
		{"deletar", func(r *Publicacoes) error { return r.Deletar(1) }, "DELETE FROM publicacoes"},
		{"curtir", func(r *Publicacoes) error { return r.Curtir(1) }, "UPDATE publicacoes"},
		{"descurtir", func(r *Publicacoes) error { return r.Descurtir(1) }, "UPDATE publicacoes"},
	}

	for _, tt := range testes {
		t.Run(tt.nome+" prepare", func(t *testing.T) {
			mock, repo := novoMockPublicacoes(t)
			mock.ExpectPrepare(tt.sql).WillReturnError(errors.New("prepare"))
			if err := tt.fn(repo); err == nil {
				t.Fatal("deveria falhar no prepare")
			}
		})
		t.Run(tt.nome+" exec", func(t *testing.T) {
			mock, repo := novoMockPublicacoes(t)
			mock.ExpectPrepare(tt.sql).ExpectExec().WillReturnError(errors.New("exec"))
			if err := tt.fn(repo); err == nil {
				t.Fatal("deveria falhar no exec")
			}
		})
	}
}

func TestRepositorioPublicacoesEscreverSucesso(t *testing.T) {
	testes := []struct {
		nome string
		fn   func(*Publicacoes) error
		sql  string
	}{
		{"atualizar", func(r *Publicacoes) error { return r.Atualizar(1, modelos.Publicacao{Titulo: "A", Conteudo: "B"}) }, "UPDATE publicacoes"},
		{"deletar", func(r *Publicacoes) error { return r.Deletar(1) }, "DELETE FROM publicacoes"},
		{"curtir", func(r *Publicacoes) error { return r.Curtir(1) }, "UPDATE publicacoes"},
		{"descurtir", func(r *Publicacoes) error { return r.Descurtir(1) }, "UPDATE publicacoes"},
	}
	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			mock, repo := novoMockPublicacoes(t)
			mock.ExpectPrepare(tt.sql).ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))
			if err := tt.fn(repo); err != nil {
				t.Fatalf("%s erro = %v", tt.nome, err)
			}
		})
	}
}

func TestRepositorioPublicacoesBuscarPorUsuario(t *testing.T) {
	mock, repo := novoMockPublicacoes(t)
	agora := time.Now()
	rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
		AddRow(1, "A", "AA", 7, 0, agora, "ana")
	mock.ExpectQuery("SELECT p.*").WithArgs(uint64(7)).WillReturnRows(rows)
	publicacoes, err := repo.BuscarPorUsuario(7)
	if err != nil || len(publicacoes) != 1 {
		t.Fatalf("BuscarPorUsuario() = %+v, %v", publicacoes, err)
	}
}

func TestRepositorioPublicacoesErrosDeConsulta(t *testing.T) {
	t.Run("buscar query erro", func(t *testing.T) {
		mock, repo := novoMockPublicacoes(t)
		mock.ExpectQuery("SELECT DISTINCT p.*").WillReturnError(errors.New("query"))
		if _, err := repo.Buscar(1); err == nil {
			t.Fatal("Buscar() deveria falhar")
		}
	})

	t.Run("buscar scan erro", func(t *testing.T) {
		mock, repo := novoMockPublicacoes(t)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow("invalido", "A", "AA", 1, 0, time.Now(), "ana")
		mock.ExpectQuery("SELECT DISTINCT p.*").WillReturnRows(rows)
		if _, err := repo.Buscar(1); err == nil {
			t.Fatal("Buscar() deveria falhar no scan")
		}
	})

	t.Run("buscar rows erro", func(t *testing.T) {
		mock, repo := novoMockPublicacoes(t)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow(1, "A", "AA", 1, 0, time.Now(), "ana").
			RowError(0, errors.New("rows"))
		mock.ExpectQuery("SELECT DISTINCT p.*").WillReturnRows(rows)
		if _, err := repo.Buscar(1); err == nil {
			t.Fatal("Buscar() deveria falhar em rows.Err")
		}
	})

	t.Run("buscar por usuario query erro", func(t *testing.T) {
		mock, repo := novoMockPublicacoes(t)
		mock.ExpectQuery("SELECT p.*").WillReturnError(errors.New("query"))
		if _, err := repo.BuscarPorUsuario(1); err == nil {
			t.Fatal("BuscarPorUsuario() deveria falhar")
		}
	})

	t.Run("buscar por usuario scan erro", func(t *testing.T) {
		mock, repo := novoMockPublicacoes(t)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow("invalido", "A", "AA", 1, 0, time.Now(), "ana")
		mock.ExpectQuery("SELECT p.*").WillReturnRows(rows)
		if _, err := repo.BuscarPorUsuario(1); err == nil {
			t.Fatal("BuscarPorUsuario() deveria falhar no scan")
		}
	})

	t.Run("buscar por id sem linhas", func(t *testing.T) {
		mock, repo := novoMockPublicacoes(t)
		mock.ExpectQuery("SELECT p.*").WillReturnRows(sqlmock.NewRows(
			[]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"},
		))
		publicacao, err := repo.BuscarPorID(1)
		if err != nil || publicacao.ID != 0 {
			t.Fatalf("BuscarPorID() = %+v, %v", publicacao, err)
		}
	})
}
