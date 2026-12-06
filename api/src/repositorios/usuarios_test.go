package repositorios

import (
	"api/api/src/modelos"
	"errors"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func novoMockUsuarios(t *testing.T) (sqlmock.Sqlmock, *Usuarios) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return mock, NovoRepositorioDeUsuarios(db)
}

func TestRepositorioUsuariosCriar(t *testing.T) {
	mock, repo := novoMockUsuarios(t)
	usuario := modelos.Usuario{Nome: "Ana", Nick: "ana", Email: "ana@example.com", Senha: "hash"}
	mock.ExpectPrepare(regexp.QuoteMeta("insert into usuarios")).ExpectExec().
		WithArgs(usuario.Nome, usuario.Nick, usuario.Email, usuario.Senha).
		WillReturnResult(sqlmock.NewResult(9, 1))
	id, err := repo.Criar(usuario)
	if err != nil || id != 9 {
		t.Fatalf("Criar() = %d, %v", id, err)
	}
}

func TestRepositorioUsuariosCriarErros(t *testing.T) {
	t.Run("prepare", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		mock.ExpectPrepare("insert into usuarios").WillReturnError(errors.New("prepare"))
		if _, err := repo.Criar(modelos.Usuario{}); err == nil {
			t.Fatal("deveria falhar")
		}
	})
	t.Run("exec", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		mock.ExpectPrepare("insert into usuarios").ExpectExec().WillReturnError(errors.New("exec"))
		if _, err := repo.Criar(modelos.Usuario{}); err == nil {
			t.Fatal("deveria falhar")
		}
	})
	t.Run("last insert", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		mock.ExpectPrepare("insert into usuarios").ExpectExec().
			WillReturnResult(sqlmock.NewErrorResult(errors.New("last insert")))
		if _, err := repo.Criar(modelos.Usuario{}); err == nil {
			t.Fatal("deveria falhar")
		}
	})
}

func TestRepositorioUsuariosConsultas(t *testing.T) {
	t.Run("buscar", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		rows := sqlmock.NewRows([]string{"id", "nome", "nick", "email", "criadoEm"}).
			AddRow(1, "Ana", "ana", "ana@example.com", time.Now())
		mock.ExpectQuery("select id, nome, nick, email, criadoEm").WithArgs("%ana%", "%ana%").WillReturnRows(rows)
		usuarios, err := repo.Buscar("ana")
		if err != nil || len(usuarios) != 1 {
			t.Fatalf("Buscar() = %+v, %v", usuarios, err)
		}
	})
	t.Run("buscar por id", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		rows := sqlmock.NewRows([]string{"id", "nome", "nick", "email", "criadoEm"}).
			AddRow(1, "Ana", "ana", "ana@example.com", time.Now())
		mock.ExpectQuery("select id, nome, nick, email, criadoEm").WithArgs(uint64(1)).WillReturnRows(rows)
		usuario, err := repo.BuscarPorID(1)
		if err != nil || usuario.ID != 1 {
			t.Fatalf("BuscarPorID() = %+v, %v", usuario, err)
		}
	})
	t.Run("buscar por email", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		rows := sqlmock.NewRows([]string{"id", "senha"}).AddRow(1, "hash")
		mock.ExpectQuery("select id, senha").WithArgs("ana@example.com").WillReturnRows(rows)
		usuario, err := repo.BuscarPorEmail("ana@example.com")
		if err != nil || usuario.ID != 1 || usuario.Senha != "hash" {
			t.Fatalf("BuscarPorEmail() = %+v, %v", usuario, err)
		}
	})
	t.Run("buscar senha", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		rows := sqlmock.NewRows([]string{"senha"}).AddRow("hash")
		mock.ExpectQuery("select senha").WithArgs(uint64(1)).WillReturnRows(rows)
		senha, err := repo.BuscarSenha(1)
		if err != nil || senha != "hash" {
			t.Fatalf("BuscarSenha() = %q, %v", senha, err)
		}
	})
	t.Run("seguidores", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		rows := sqlmock.NewRows([]string{"id", "nome", "nick", "email", "criadoEm"}).
			AddRow(2, "Bia", "bia", "bia@example.com", time.Now())
		mock.ExpectQuery("select u.id").WithArgs(uint64(1)).WillReturnRows(rows)
		usuarios, err := repo.BuscarSeguidores(1)
		if err != nil || len(usuarios) != 1 {
			t.Fatalf("BuscarSeguidores() = %+v, %v", usuarios, err)
		}
	})
	t.Run("seguindo", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		rows := sqlmock.NewRows([]string{"id", "nome", "nick", "email", "criadoEm"}).
			AddRow(2, "Bia", "bia", "bia@example.com", time.Now())
		mock.ExpectQuery("select u.id").WithArgs(uint64(1)).WillReturnRows(rows)
		usuarios, err := repo.BuscarSeguindo(1)
		if err != nil || len(usuarios) != 1 {
			t.Fatalf("BuscarSeguindo() = %+v, %v", usuarios, err)
		}
	})
}

func TestRepositorioUsuariosConsultasErros(t *testing.T) {
	testes := []struct {
		nome string
		sql  string
		fn   func(*Usuarios) error
	}{
		{"buscar", "select id, nome, nick, email, criadoEm", func(r *Usuarios) error { _, err := r.Buscar("ana"); return err }},
		{"buscar por id", "select id, nome, nick, email, criadoEm", func(r *Usuarios) error { _, err := r.BuscarPorID(1); return err }},
		{"buscar por email", "select id, senha", func(r *Usuarios) error { _, err := r.BuscarPorEmail("ana@example.com"); return err }},
		{"buscar senha", "select senha", func(r *Usuarios) error { _, err := r.BuscarSenha(1); return err }},
		{"seguidores", "select u.id", func(r *Usuarios) error { _, err := r.BuscarSeguidores(1); return err }},
		{"seguindo", "select u.id", func(r *Usuarios) error { _, err := r.BuscarSeguindo(1); return err }},
	}
	for _, tt := range testes {
		t.Run(tt.nome, func(t *testing.T) {
			mock, repo := novoMockUsuarios(t)
			mock.ExpectQuery(tt.sql).WillReturnError(errors.New("query"))
			if err := tt.fn(repo); err == nil {
				t.Fatal("deveria falhar")
			}
		})
	}
}

func TestRepositorioUsuariosEscrever(t *testing.T) {
	testes := []struct {
		nome string
		sql  string
		fn   func(*Usuarios) error
	}{
		{"atualizar", "update usuarios set nome", func(r *Usuarios) error {
			return r.Atualizar(1, modelos.Usuario{Nome: "Ana", Nick: "ana", Email: "ana@example.com"})
		}},
		{"deletar", "delete from usuarios", func(r *Usuarios) error { return r.Deletar(1) }},
		{"seguir", "insert ignore into seguidores", func(r *Usuarios) error { return r.Seguir(1, 2) }},
		{"parar seguir", "delete from seguidores", func(r *Usuarios) error { return r.PararDeSeguir(1, 2) }},
		{"atualizar senha", "update usuarios set senha", func(r *Usuarios) error { return r.AtualizarSenha(1, "hash") }},
	}
	for _, tt := range testes {
		t.Run(tt.nome+" sucesso", func(t *testing.T) {
			mock, repo := novoMockUsuarios(t)
			mock.ExpectPrepare(tt.sql).ExpectExec().WillReturnResult(sqlmock.NewResult(0, 1))
			if err := tt.fn(repo); err != nil {
				t.Fatalf("erro = %v", err)
			}
		})
		t.Run(tt.nome+" prepare", func(t *testing.T) {
			mock, repo := novoMockUsuarios(t)
			mock.ExpectPrepare(tt.sql).WillReturnError(errors.New("prepare"))
			if err := tt.fn(repo); err == nil {
				t.Fatal("deveria falhar")
			}
		})
		t.Run(tt.nome+" exec", func(t *testing.T) {
			mock, repo := novoMockUsuarios(t)
			mock.ExpectPrepare(tt.sql).ExpectExec().WillReturnError(errors.New("exec"))
			if err := tt.fn(repo); err == nil {
				t.Fatal("deveria falhar")
			}
		})
	}
}

func TestRepositorioUsuariosErrosDeConsulta(t *testing.T) {
	t.Run("buscar scan erro", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		rows := sqlmock.NewRows([]string{"id", "nome", "nick", "email", "criadoEm"}).
			AddRow("invalido", "Ana", "ana", "ana@example.com", time.Now())
		mock.ExpectQuery("select id, nome, nick, email, criadoEm").WillReturnRows(rows)
		if _, err := repo.Buscar("ana"); err == nil {
			t.Fatal("Buscar() deveria falhar no scan")
		}
	})

	t.Run("buscar rows erro", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		rows := sqlmock.NewRows([]string{"id", "nome", "nick", "email", "criadoEm"}).
			AddRow(1, "Ana", "ana", "ana@example.com", time.Now()).RowError(0, errors.New("rows"))
		mock.ExpectQuery("select id, nome, nick, email, criadoEm").WillReturnRows(rows)
		if _, err := repo.Buscar("ana"); err == nil {
			t.Fatal("Buscar() deveria falhar em rows.Err")
		}
	})

	t.Run("buscar por id scan erro", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		rows := sqlmock.NewRows([]string{"id", "nome", "nick", "email", "criadoEm"}).
			AddRow("invalido", "Ana", "ana", "ana@example.com", time.Now())
		mock.ExpectQuery("select id, nome, nick, email, criadoEm").WillReturnRows(rows)
		if _, err := repo.BuscarPorID(1); err == nil {
			t.Fatal("BuscarPorID() deveria falhar no scan")
		}
	})

	t.Run("buscar por id sem linhas", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		mock.ExpectQuery("select id, nome, nick, email, criadoEm").
			WillReturnRows(sqlmock.NewRows([]string{"id", "nome", "nick", "email", "criadoEm"}))
		usuario, err := repo.BuscarPorID(1)
		if err != nil || usuario.ID != 0 {
			t.Fatalf("BuscarPorID() = %+v, %v", usuario, err)
		}
	})

	t.Run("buscar por email scan erro", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		rows := sqlmock.NewRows([]string{"id", "senha"}).AddRow("invalido", "hash")
		mock.ExpectQuery("select id, senha").WillReturnRows(rows)
		if _, err := repo.BuscarPorEmail("ana@example.com"); err == nil {
			t.Fatal("BuscarPorEmail() deveria falhar no scan")
		}
	})

	t.Run("buscar por email sem linhas", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		mock.ExpectQuery("select id, senha").
			WillReturnRows(sqlmock.NewRows([]string{"id", "senha"}))
		usuario, err := repo.BuscarPorEmail("ana@example.com")
		if err != nil || usuario.ID != 0 {
			t.Fatalf("BuscarPorEmail() = %+v, %v", usuario, err)
		}
	})

	t.Run("buscar senha scan erro", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		rows := sqlmock.NewRows([]string{"senha"}).AddRow(nil)
		mock.ExpectQuery("select senha").WillReturnRows(rows)
		if _, err := repo.BuscarSenha(1); err == nil {
			t.Fatal("BuscarSenha() deveria falhar no scan")
		}
	})

	t.Run("buscar senha sem linhas", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		mock.ExpectQuery("select senha").
			WillReturnRows(sqlmock.NewRows([]string{"senha"}))
		senha, err := repo.BuscarSenha(1)
		if err != nil || senha != "" {
			t.Fatalf("BuscarSenha() = %q, %v", senha, err)
		}
	})

	t.Run("seguidores scan erro", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		rows := sqlmock.NewRows([]string{"id", "nome", "nick", "email", "criadoEm"}).
			AddRow("invalido", "Ana", "ana", "ana@example.com", time.Now())
		mock.ExpectQuery("select u.id").WillReturnRows(rows)
		if _, err := repo.BuscarSeguidores(1); err == nil {
			t.Fatal("BuscarSeguidores() deveria falhar no scan")
		}
	})

	t.Run("seguindo scan erro", func(t *testing.T) {
		mock, repo := novoMockUsuarios(t)
		rows := sqlmock.NewRows([]string{"id", "nome", "nick", "email", "criadoEm"}).
			AddRow("invalido", "Ana", "ana", "ana@example.com", time.Now())
		mock.ExpectQuery("select u.id").WillReturnRows(rows)
		if _, err := repo.BuscarSeguindo(1); err == nil {
			t.Fatal("BuscarSeguindo() deveria falhar no scan")
		}
	})
}
