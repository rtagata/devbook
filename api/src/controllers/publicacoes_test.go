package controllers

import (
	"api/api/src/banco"
	"api/api/src/config"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	jwt "github.com/dgrijalva/jwt-go"
	"github.com/gorilla/mux"
)

func tokenTeste(t *testing.T, usuarioID uint64) string {
	t.Helper()
	config.SecretKey = []byte("chave-de-teste")
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"authorized": true,
		"exp":        4102444800,
		"usuarioId":  usuarioID,
	})
	resultado, err := token.SignedString(config.SecretKey)
	if err != nil {
		t.Fatal(err)
	}
	return resultado
}

func requisicaoComToken(t *testing.T, metodo, uri string, corpo string, usuarioID uint64) *http.Request {
	t.Helper()
	req := httptest.NewRequest(metodo, uri, strings.NewReader(corpo))
	req.Header.Set("Authorization", "Bearer "+tokenTeste(t, usuarioID))
	return req
}

func TestControllersPublicacoes(t *testing.T) {
	t.Run("criar sucesso", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectPrepare("INSERT INTO publicacoes").ExpectExec().
			WithArgs("Titulo", "Conteudo", uint64(1)).
			WillReturnResult(sqlmock.NewResult(10, 1))
		req := requisicaoComToken(t, http.MethodPost, "/publicacoes", `{"titulo":"Titulo","conteudo":"Conteudo"}`, 1)
		rec := httptest.NewRecorder()
		CriarPublicacao(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("criar token invalido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/publicacoes", strings.NewReader(`{}`))
		rec := httptest.NewRecorder()
		CriarPublicacao(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("criar json invalido", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPost, "/publicacoes", `{`, 1)
		rec := httptest.NewRecorder()
		CriarPublicacao(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("criar dados invalidos", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPost, "/publicacoes", `{}`, 1)
		rec := httptest.NewRecorder()
		CriarPublicacao(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar todas", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow(1, "A", "AA", 1, 0, time.Now(), "ana")
		mock.ExpectQuery("SELECT DISTINCT p.*").WithArgs(uint64(1), uint64(1)).WillReturnRows(rows)
		req := requisicaoComToken(t, http.MethodGet, "/publicacoes", "", 1)
		rec := httptest.NewRecorder()
		BuscarPublicacoes(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar por id", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow(1, "A", "AA", 1, 0, time.Now(), "ana")
		mock.ExpectQuery("SELECT p.*").WithArgs(uint64(1)).WillReturnRows(rows)
		req := httptest.NewRequest(http.MethodGet, "/publicacoes/1", nil)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		BuscarPublicacao(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar por id invalido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/publicacoes/x", nil)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "x"})
		rec := httptest.NewRecorder()
		BuscarPublicacao(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar sucesso", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow(1, "A", "AA", 1, 0, time.Now(), "ana")
		mock.ExpectQuery("SELECT p.*").WithArgs(uint64(1)).WillReturnRows(rows)
		mock.ExpectPrepare("UPDATE publicacoes").ExpectExec().
			WithArgs("Novo", "Novo conteudo", uint64(1)).
			WillReturnResult(sqlmock.NewResult(0, 1))
		req := requisicaoComToken(t, http.MethodPut, "/publicacoes/1", `{"titulo":"Novo","conteudo":"Novo conteudo"}`, 1)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		AtualizarPublicacao(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("deletar sucesso", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow(1, "A", "AA", 1, 0, time.Now(), "ana")
		mock.ExpectQuery("SELECT p.*").WithArgs(uint64(1)).WillReturnRows(rows)
		mock.ExpectPrepare("DELETE FROM publicacoes").ExpectExec().
			WithArgs(uint64(1)).WillReturnResult(sqlmock.NewResult(0, 1))
		req := requisicaoComToken(t, http.MethodDelete, "/publicacoes/1", "", 1)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		DeletarPublicacao(rec, req)
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar por usuario", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"})
		mock.ExpectQuery("SELECT p.*").WithArgs(uint64(1)).WillReturnRows(rows)
		req := httptest.NewRequest(http.MethodGet, "/usuarios/1/publicacoes", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		BuscarPublicacoesPorUsuario(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("curtir e descurtir", func(t *testing.T) {
		for _, fn := range []struct {
			nome string
			sql  string
			call http.HandlerFunc
		}{
			{"curtir", "UPDATE publicacoes SET curtidas", CurtirPublicacao},
			{"descurtir", "UPDATE publicacoes SET curtidas", DescurtirPublicacao},
		} {
			t.Run(fn.nome, func(t *testing.T) {
				db, mock, _ := sqlmock.New()
				defer db.Close()
				usarBancoMock(t, db)
				mock.ExpectPrepare(fn.sql).ExpectExec().WithArgs(uint64(1)).WillReturnResult(sqlmock.NewResult(0, 1))
				req := httptest.NewRequest(http.MethodPost, "/publicacoes/1/"+fn.nome, nil)
				req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
				rec := httptest.NewRecorder()
				fn.call(rec, req)
				if rec.Code != http.StatusNoContent {
					t.Fatalf("status = %d", rec.Code)
				}
			})
		}
	})

	t.Run("banco indisponivel", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		t.Cleanup(func() { banco.Conectar = original })
		req := requisicaoComToken(t, http.MethodGet, "/publicacoes", "", 1)
		rec := httptest.NewRecorder()
		BuscarPublicacoes(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})
}

func TestControllersPublicacoesErrosDeEntrada(t *testing.T) {
	t.Run("atualizar sem token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPut, "/publicacoes/1", strings.NewReader(`{}`))
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		AtualizarPublicacao(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar publicacao id invalido", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPut, "/publicacoes/x", `{}`, 1)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "x"})
		rec := httptest.NewRecorder()
		AtualizarPublicacao(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar corpo ilegivel", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow(1, "A", "AA", 1, 0, time.Now(), "ana")
		mock.ExpectQuery("SELECT p.*").WithArgs(uint64(1)).WillReturnRows(rows)
		req := requisicaoComToken(t, http.MethodPut, "/publicacoes/1", "", 1)
		req.Body = erroReader{}
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		AtualizarPublicacao(rec, req)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar publicacao de outro usuario", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow(1, "A", "AA", 2, 0, time.Now(), "bia")
		mock.ExpectQuery("SELECT p.*").WithArgs(uint64(1)).WillReturnRows(rows)
		req := requisicaoComToken(t, http.MethodPut, "/publicacoes/1", `{}`, 1)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		AtualizarPublicacao(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar json invalido", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow(1, "A", "AA", 1, 0, time.Now(), "ana")
		mock.ExpectQuery("SELECT p.*").WithArgs(uint64(1)).WillReturnRows(rows)
		req := requisicaoComToken(t, http.MethodPut, "/publicacoes/1", `{`, 1)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		AtualizarPublicacao(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("deletar sem token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/publicacoes/1", nil)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		DeletarPublicacao(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("deletar id invalido", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodDelete, "/publicacoes/x", "", 1)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "x"})
		rec := httptest.NewRecorder()
		DeletarPublicacao(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("deletar publicacao de outro usuario", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow(1, "A", "AA", 2, 0, time.Now(), "bia")
		mock.ExpectQuery("SELECT p.*").WithArgs(uint64(1)).WillReturnRows(rows)
		req := requisicaoComToken(t, http.MethodDelete, "/publicacoes/1", "", 1)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		DeletarPublicacao(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("curtir id invalido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/publicacoes/x/curtir", nil)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "x"})
		rec := httptest.NewRecorder()
		CurtirPublicacao(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("descurtir id invalido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/publicacoes/x/descurtir", nil)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "x"})
		rec := httptest.NewRecorder()
		DescurtirPublicacao(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar por usuario id invalido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/usuarios/x/publicacoes", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "x"})
		rec := httptest.NewRecorder()
		BuscarPublicacoesPorUsuario(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})
}

func TestControllersPublicacoesErrosSQL(t *testing.T) {
	t.Run("criar corpo ilegivel", func(t *testing.T) {
		req := requisicaoComToken(t, http.MethodPost, "/publicacoes", "", 1)
		req.Body = erroReader{}
		rec := httptest.NewRecorder()
		CriarPublicacao(rec, req)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("criar banco indisponivel", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		t.Cleanup(func() { banco.Conectar = original })
		req := requisicaoComToken(t, http.MethodPost, "/publicacoes",
			`{"titulo":"A","conteudo":"AA"}`, 1)
		rec := httptest.NewRecorder()
		CriarPublicacao(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("criar repositorio falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectPrepare("INSERT INTO publicacoes").ExpectExec().WillReturnError(errors.New("sql"))
		req := requisicaoComToken(t, http.MethodPost, "/publicacoes",
			`{"titulo":"A","conteudo":"AA"}`, 1)
		rec := httptest.NewRecorder()
		CriarPublicacao(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar todas sem token", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/publicacoes", nil)
		rec := httptest.NewRecorder()
		BuscarPublicacoes(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar todas repositorio falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectQuery("SELECT DISTINCT p.*").WillReturnError(errors.New("sql"))
		req := requisicaoComToken(t, http.MethodGet, "/publicacoes", "", 1)
		rec := httptest.NewRecorder()
		BuscarPublicacoes(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar por id banco indisponivel", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		t.Cleanup(func() { banco.Conectar = original })
		req := httptest.NewRequest(http.MethodGet, "/publicacoes/1", nil)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		BuscarPublicacao(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar por id repositorio falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectQuery("SELECT p.*").WillReturnError(errors.New("sql"))
		req := httptest.NewRequest(http.MethodGet, "/publicacoes/1", nil)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		BuscarPublicacao(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar banco indisponivel", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		t.Cleanup(func() { banco.Conectar = original })
		req := requisicaoComToken(t, http.MethodPut, "/publicacoes/1",
			`{"titulo":"A","conteudo":"AA"}`, 1)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		AtualizarPublicacao(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar busca falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectQuery("SELECT p.*").WillReturnError(errors.New("sql"))
		req := requisicaoComToken(t, http.MethodPut, "/publicacoes/1",
			`{"titulo":"A","conteudo":"AA"}`, 1)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		AtualizarPublicacao(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar dados invalidos", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow(1, "A", "AA", 1, 0, time.Now(), "ana")
		mock.ExpectQuery("SELECT p.*").WithArgs(uint64(1)).WillReturnRows(rows)
		req := requisicaoComToken(t, http.MethodPut, "/publicacoes/1", `{}`, 1)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		AtualizarPublicacao(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("atualizar exec falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow(1, "A", "AA", 1, 0, time.Now(), "ana")
		mock.ExpectQuery("SELECT p.*").WithArgs(uint64(1)).WillReturnRows(rows)
		mock.ExpectPrepare("UPDATE publicacoes").ExpectExec().WillReturnError(errors.New("sql"))
		req := requisicaoComToken(t, http.MethodPut, "/publicacoes/1",
			`{"titulo":"Novo","conteudo":"Novo conteudo"}`, 1)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		AtualizarPublicacao(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("deletar banco indisponivel", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		t.Cleanup(func() { banco.Conectar = original })
		req := requisicaoComToken(t, http.MethodDelete, "/publicacoes/1", "", 1)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		DeletarPublicacao(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("deletar busca falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectQuery("SELECT p.*").WillReturnError(errors.New("sql"))
		req := requisicaoComToken(t, http.MethodDelete, "/publicacoes/1", "", 1)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		DeletarPublicacao(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("deletar exec falha", func(t *testing.T) {
		db, mock, _ := sqlmock.New()
		defer db.Close()
		usarBancoMock(t, db)
		rows := sqlmock.NewRows([]string{"id", "titulo", "conteudo", "autor_id", "curtidas", "criado_em", "nick"}).
			AddRow(1, "A", "AA", 1, 0, time.Now(), "ana")
		mock.ExpectQuery("SELECT p.*").WithArgs(uint64(1)).WillReturnRows(rows)
		mock.ExpectPrepare("DELETE FROM publicacoes").ExpectExec().WillReturnError(errors.New("sql"))
		req := requisicaoComToken(t, http.MethodDelete, "/publicacoes/1", "", 1)
		req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
		rec := httptest.NewRecorder()
		DeletarPublicacao(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("buscar por usuario banco e repositorio falham", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		req := httptest.NewRequest(http.MethodGet, "/usuarios/1/publicacoes", nil)
		req = mux.SetURLVars(req, map[string]string{"usuarioId": "1"})
		rec := httptest.NewRecorder()
		BuscarPublicacoesPorUsuario(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status banco = %d", rec.Code)
		}

		db, mock, _ := sqlmock.New()
		defer db.Close()
		banco.Conectar = func() (*sql.DB, error) { return db, nil }
		mock.ExpectQuery("SELECT p.*").WillReturnError(errors.New("sql"))
		rec = httptest.NewRecorder()
		BuscarPublicacoesPorUsuario(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status sql = %d", rec.Code)
		}
		banco.Conectar = original
	})

	t.Run("curtir e descurtir falham", func(t *testing.T) {
		for _, fn := range []struct {
			name string
			call http.HandlerFunc
			sql  string
		}{
			{"curtir", CurtirPublicacao, "UPDATE publicacoes"},
			{"descurtir", DescurtirPublicacao, "UPDATE publicacoes"},
		} {
			t.Run(fn.name+" banco", func(t *testing.T) {
				original := banco.Conectar
				banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
				t.Cleanup(func() { banco.Conectar = original })
				req := httptest.NewRequest(http.MethodPost, "/publicacoes/1/"+fn.name, nil)
				req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
				rec := httptest.NewRecorder()
				fn.call(rec, req)
				if rec.Code != http.StatusInternalServerError {
					t.Fatalf("status = %d", rec.Code)
				}
			})

			t.Run(fn.name+" sql", func(t *testing.T) {
				db, mock, _ := sqlmock.New()
				defer db.Close()
				usarBancoMock(t, db)
				mock.ExpectPrepare(fn.sql).ExpectExec().WillReturnError(errors.New("sql"))
				req := httptest.NewRequest(http.MethodPost, "/publicacoes/1/"+fn.name, nil)
				req = mux.SetURLVars(req, map[string]string{"publicacaoId": "1"})
				rec := httptest.NewRecorder()
				fn.call(rec, req)
				if rec.Code != http.StatusInternalServerError {
					t.Fatalf("status = %d", rec.Code)
				}
			})
		}
	})
}
