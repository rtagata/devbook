package controllers

import (
	"api/api/src/banco"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"golang.org/x/crypto/bcrypt"
)

func TestControllersUsuariosCriarEBuscar(t *testing.T) {
	t.Run("criar sucesso", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectPrepare("insert into usuarios").ExpectExec().
			WillReturnResult(sqlmock.NewResult(1, 1))
		req := httptest.NewRequest(http.MethodPost, "/usuarios", strings.NewReader(
			`{"nome":"Ana","nick":"ana","email":"ana@example.com","senha":"123456"}`,
		))
		rec := httptest.NewRecorder()
		CriarUsuario(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("criar json invalido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/usuarios", strings.NewReader("{"))
		rec := httptest.NewRecorder()
		CriarUsuario(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("criar dados invalidos", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/usuarios", strings.NewReader(`{}`))
		rec := httptest.NewRecorder()
		CriarUsuario(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar usuarios", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "nome", "nick", "email", "criadoEm"}).
			AddRow(1, "Ana", "ana", "ana@example.com", time.Now())
		mock.ExpectQuery("select id, nome, nick, email, criadoEm").
			WithArgs("%ana%", "%ana%").WillReturnRows(rows)
		req := httptest.NewRequest(http.MethodGet, "/usuarios?usuario=ana", nil)
		rec := httptest.NewRecorder()
		BuscarUsuarios(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar usuario por id", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "nome", "nick", "email", "criadoEm"}).
			AddRow(1, "Ana", "ana", "ana@example.com", time.Now())
		mock.ExpectQuery("select id, nome, nick, email, criadoEm").
			WithArgs(uint64(1)).WillReturnRows(rows)
		req := httptest.NewRequest(http.MethodGet, "/usuarios/1", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		BuscarUsuario(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar usuario id invalido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/usuarios/x", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "x"})
		rec := httptest.NewRecorder()
		BuscarUsuario(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})
}

func TestControllersUsuariosAtualizarExcluirESeguir(t *testing.T) {
	t.Run("atualizar sucesso", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectPrepare("update usuarios set nome").ExpectExec().
			WillReturnResult(sqlmock.NewResult(0, 1))
		req := requisicaoComToken(t, http.MethodPut, "/usuarios/1",
			`{"nome":"Ana Nova","nick":"ana","email":"ana@example.com"}`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarUsuario(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar outro usuario", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPut, "/usuarios/2", `{}`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "2"})
		rec := httptest.NewRecorder()
		AtualizarUsuario(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("excluir sucesso", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectPrepare("delete from usuarios").ExpectExec().
			WillReturnResult(sqlmock.NewResult(0, 1))
		req := requisicaoComToken(t, http.MethodDelete, "/usuarios/1", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		ExcluirUsuario(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("seguir sucesso", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectPrepare("insert ignore into seguidores").ExpectExec().
			WillReturnResult(sqlmock.NewResult(0, 1))
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/2/seguir", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "2"})
		rec := httptest.NewRecorder()
		SeguirUsuario(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("seguir a si mesmo", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/1/seguir", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		SeguirUsuario(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("parar de seguir sucesso", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectPrepare("delete from seguidores").ExpectExec().
			WillReturnResult(sqlmock.NewResult(0, 1))
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/2/parar-de-seguir", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "2"})
		rec := httptest.NewRecorder()
		PararDeSeguirUsuario(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d", rec.Code)
		}
	})
}

func TestControllersUsuariosSeguidoresSeguindoESenha(t *testing.T) {
	t.Run("buscar seguidores", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "nome", "nick", "email", "criadoEm"})
		mock.ExpectQuery("select u.id").WithArgs(uint64(1)).WillReturnRows(rows)
		req := httptest.NewRequest(http.MethodGet, "/usuarios/1/seguidores", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		BuscarSeguidores(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar seguindo", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "nome", "nick", "email", "criadoEm"})
		mock.ExpectQuery("select u.id").WithArgs(uint64(1)).WillReturnRows(rows)
		req := httptest.NewRequest(http.MethodGet, "/usuarios/1/seguindo", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		BuscarSeguindo(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar senha sucesso", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		hash, _ := bcrypt.GenerateFromPassword([]byte("senha-atual"), bcrypt.DefaultCost)
		rows := sqlmock.NewRows([]string{"senha"}).AddRow(string(hash))
		mock.ExpectQuery("select senha").WithArgs(uint64(1)).WillReturnRows(rows)
		mock.ExpectPrepare("update usuarios set senha").ExpectExec().
			WillReturnResult(sqlmock.NewResult(0, 1))
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/1/atualizar-senha",
			`{"atual":"senha-atual","nova":"senha-nova"}`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarSenha(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d", rec.Code)
		}
	})
}

func TestControllersUsuariosErros(t *testing.T) {
	t.Run("criar corpo ilegivel", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/usuarios", erroReader{})
		rec := httptest.NewRecorder()
		CriarUsuario(rec, req)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("criar banco indisponivel", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		t.Cleanup(func() { banco.Conectar = original })
		req := httptest.NewRequest(http.MethodPost, "/usuarios",
			strings.NewReader(`{"nome":"Ana","nick":"ana","email":"ana@example.com","senha":"123456"}`))
		rec := httptest.NewRecorder()
		CriarUsuario(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar usuarios banco indisponivel", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		t.Cleanup(func() { banco.Conectar = original })
		req := httptest.NewRequest(http.MethodGet, "/usuarios?usuario=ana", nil)
		rec := httptest.NewRecorder()
		BuscarUsuarios(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar usuario banco indisponivel", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		t.Cleanup(func() { banco.Conectar = original })
		req := httptest.NewRequest(http.MethodGet, "/usuarios/1", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		BuscarUsuario(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar sem token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/usuarios/1", strings.NewReader(`{}`))
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarUsuario(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar id invalido", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPut, "/usuarios/x", `{}`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "x"})
		rec := httptest.NewRecorder()
		AtualizarUsuario(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar corpo ilegivel", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPut, "/usuarios/1", "", 1)
		req.Body = erroReader{}
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarUsuario(rec, req)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar json invalido", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPut, "/usuarios/1", `{`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarUsuario(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar dados invalidos", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPut, "/usuarios/1", `{}`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarUsuario(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("excluir sem token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/usuarios/1", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		ExcluirUsuario(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("excluir id invalido", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodDelete, "/usuarios/x", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "x"})
		rec := httptest.NewRecorder()
		ExcluirUsuario(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("excluir outro usuario", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodDelete, "/usuarios/2", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "2"})
		rec := httptest.NewRecorder()
		ExcluirUsuario(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("seguir sem token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/usuarios/2/seguir", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "2"})
		rec := httptest.NewRecorder()
		SeguirUsuario(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("seguir id invalido", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/x/seguir", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "x"})
		rec := httptest.NewRecorder()
		SeguirUsuario(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("parar de seguir sem token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/usuarios/2/parar-de-seguir", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "2"})
		rec := httptest.NewRecorder()
		PararDeSeguirUsuario(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("parar de seguir id invalido", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/x/parar-de-seguir", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "x"})
		rec := httptest.NewRecorder()
		PararDeSeguirUsuario(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("parar de seguir a si mesmo", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/1/parar-de-seguir", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		PararDeSeguirUsuario(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar seguidores id invalido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/usuarios/x/seguidores", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "x"})
		rec := httptest.NewRecorder()
		BuscarSeguidores(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar seguindo id invalido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/usuarios/x/seguindo", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "x"})
		rec := httptest.NewRecorder()
		BuscarSeguindo(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar senha sem token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/usuarios/1/atualizar-senha", strings.NewReader(`{}`))
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarSenha(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar senha id invalido", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/x/atualizar-senha", `{}`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "x"})
		rec := httptest.NewRecorder()
		AtualizarSenha(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar senha outro usuario", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/2/atualizar-senha", `{}`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "2"})
		rec := httptest.NewRecorder()
		AtualizarSenha(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar senha corpo ilegivel", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/1/atualizar-senha", "", 1)
		req.Body = erroReader{}
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarSenha(rec, req)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar senha json invalido", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/1/atualizar-senha", `{`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarSenha(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})
}

func TestControllersUsuariosErrosSQL(t *testing.T) {
	t.Run("criar repositorio falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectPrepare("insert into usuarios").ExpectExec().WillReturnError(errors.New("sql"))
		req := httptest.NewRequest(http.MethodPost, "/usuarios",
			strings.NewReader(`{"nome":"Ana","nick":"ana","email":"ana@example.com","senha":"123456"}`))
		rec := httptest.NewRecorder()
		CriarUsuario(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar usuarios repositorio falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectQuery("select id, nome, nick, email, criadoEm").WillReturnError(errors.New("sql"))
		req := httptest.NewRequest(http.MethodGet, "/usuarios?usuario=ana", nil)
		rec := httptest.NewRecorder()
		BuscarUsuarios(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar usuario repositorio falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectQuery("select id, nome, nick, email, criadoEm").WillReturnError(errors.New("sql"))
		req := httptest.NewRequest(http.MethodGet, "/usuarios/1", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		BuscarUsuario(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar banco indisponivel", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		t.Cleanup(func() { banco.Conectar = original })
		req := requisicaoComToken(t, http.MethodPut, "/usuarios/1",
			`{"nome":"Ana","nick":"ana","email":"ana@example.com"}`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarUsuario(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar repositorio falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectPrepare("update usuarios set nome").ExpectExec().WillReturnError(errors.New("sql"))
		req := requisicaoComToken(t, http.MethodPut, "/usuarios/1",
			`{"nome":"Ana","nick":"ana","email":"ana@example.com"}`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarUsuario(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("excluir banco indisponivel", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		t.Cleanup(func() { banco.Conectar = original })
		req := requisicaoComToken(t, http.MethodDelete, "/usuarios/1", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		ExcluirUsuario(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("excluir repositorio falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectPrepare("delete from usuarios").ExpectExec().WillReturnError(errors.New("sql"))
		req := requisicaoComToken(t, http.MethodDelete, "/usuarios/1", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		ExcluirUsuario(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("seguir repositorio falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectPrepare("insert ignore into seguidores").ExpectExec().WillReturnError(errors.New("sql"))
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/2/seguir", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "2"})
		rec := httptest.NewRecorder()
		SeguirUsuario(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("parar de seguir repositorio falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectPrepare("delete from seguidores").ExpectExec().WillReturnError(errors.New("sql"))
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/2/parar-de-seguir", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "2"})
		rec := httptest.NewRecorder()
		PararDeSeguirUsuario(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("seguir e parar banco indisponivel", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		t.Cleanup(func() { banco.Conectar = original })

		req := requisicaoComToken(t, http.MethodPost, "/usuarios/2/seguir", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "2"})
		rec := httptest.NewRecorder()
		SeguirUsuario(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("seguir status = %d", rec.Code)
		}

		req = requisicaoComToken(t, http.MethodPost, "/usuarios/2/parar-de-seguir", "", 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "2"})
		rec = httptest.NewRecorder()
		PararDeSeguirUsuario(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("parar seguir status = %d", rec.Code)
		}
	})

	t.Run("buscar seguidores banco e sql falham", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		req := httptest.NewRequest(http.MethodGet, "/usuarios/1/seguidores", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		BuscarSeguidores(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("banco status = %d", rec.Code)
		}

		db, mock, _ := sqlmock.New()
		defer db.Close()
		banco.Conectar = func() (*sql.DB, error) { return db, nil }
		mock.ExpectQuery("select u.id").WillReturnError(errors.New("sql"))
		rec = httptest.NewRecorder()
		BuscarSeguidores(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("sql status = %d", rec.Code)
		}
		banco.Conectar = original
	})

	t.Run("buscar seguindo banco e sql falham", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		req := httptest.NewRequest(http.MethodGet, "/usuarios/1/seguindo", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		BuscarSeguindo(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("banco status = %d", rec.Code)
		}

		db, mock, _ := sqlmock.New()
		defer db.Close()
		banco.Conectar = func() (*sql.DB, error) { return db, nil }
		mock.ExpectQuery("select u.id").WillReturnError(errors.New("sql"))
		rec = httptest.NewRecorder()
		BuscarSeguindo(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("sql status = %d", rec.Code)
		}
		banco.Conectar = original
	})

	t.Run("atualizar senha banco indisponivel", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		t.Cleanup(func() { banco.Conectar = original })
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/1/atualizar-senha",
			`{"atual":"senha-atual","nova":"senha-nova"}`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarSenha(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar senha busca falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectQuery("select senha").WillReturnError(errors.New("sql"))
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/1/atualizar-senha",
			`{"atual":"senha-atual","nova":"senha-nova"}`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarSenha(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar senha atual incorreta", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		hash, _ := bcrypt.GenerateFromPassword([]byte("outra-senha"), bcrypt.DefaultCost)
		mock.ExpectQuery("select senha").WithArgs(uint64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"senha"}).AddRow(string(hash)))
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/1/atualizar-senha",
			`{"atual":"senha-atual","nova":"senha-nova"}`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarSenha(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar senha hash falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		hash, _ := bcrypt.GenerateFromPassword([]byte("senha-atual"), bcrypt.DefaultCost)
		mock.ExpectQuery("select senha").WithArgs(uint64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"senha"}).AddRow(string(hash)))
		nova := strings.Repeat("x", 73)
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/1/atualizar-senha",
			`{"atual":"senha-atual","nova":"`+nova+`"}`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarSenha(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar senha repositorio falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		hash, _ := bcrypt.GenerateFromPassword([]byte("senha-atual"), bcrypt.DefaultCost)
		mock.ExpectQuery("select senha").WithArgs(uint64(1)).
			WillReturnRows(sqlmock.NewRows([]string{"senha"}).AddRow(string(hash)))
		mock.ExpectPrepare("update usuarios set senha").ExpectExec().WillReturnError(errors.New("sql"))
		req := requisicaoComToken(t, http.MethodPost, "/usuarios/1/atualizar-senha",
			`{"atual":"senha-atual","nova":"senha-nova"}`, 1)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		AtualizarSenha(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})
}
