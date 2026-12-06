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

	"github.com/DATA-DOG/go-sqlmock"
	"golang.org/x/crypto/bcrypt"
)

type erroReader struct{}

func (erroReader) Read([]byte) (int, error) { return 0, errors.New("erro de leitura") }
func (erroReader) Close() error             { return nil }

func usarBancoMock(t *testing.T, db *sql.DB) {
	t.Helper()
	original := banco.Conectar
	banco.Conectar = func() (*sql.DB, error) { return db, nil }
	t.Cleanup(func() { banco.Conectar = original })
}

func TestLogin(t *testing.T) {
	config.SecretKey = []byte("chave-de-teste")

	t.Run("corpo ilegivel", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/login", erroReader{})
		rec := httptest.NewRecorder()
		Login(rec, req)
		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("json invalido", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader("{"))
		rec := httptest.NewRecorder()
		Login(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("banco indisponivel", func(t *testing.T) {
		original := banco.Conectar
		banco.Conectar = func() (*sql.DB, error) { return nil, errors.New("banco") }
		t.Cleanup(func() { banco.Conectar = original })
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"ana@example.com","senha":"123"}`))
		rec := httptest.NewRecorder()
		Login(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("usuario nao encontrado", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		usarBancoMock(t, db)
		mock.ExpectQuery("select id, senha").WithArgs("ana@example.com").WillReturnError(errors.New("not found"))
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"ana@example.com","senha":"123"}`))
		rec := httptest.NewRecorder()
		Login(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("senha invalida", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		usarBancoMock(t, db)
		hash, _ := bcrypt.GenerateFromPassword([]byte("senha-certa"), bcrypt.DefaultCost)
		rows := sqlmock.NewRows([]string{"id", "senha"}).AddRow(1, string(hash))
		mock.ExpectQuery("select id, senha").WithArgs("ana@example.com").WillReturnRows(rows)
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"ana@example.com","senha":"senha-errada"}`))
		rec := httptest.NewRecorder()
		Login(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("sucesso", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		usarBancoMock(t, db)
		hash, _ := bcrypt.GenerateFromPassword([]byte("123"), bcrypt.DefaultCost)
		rows := sqlmock.NewRows([]string{"id", "senha"}).AddRow(1, string(hash))
		mock.ExpectQuery("select id, senha").WithArgs("ana@example.com").WillReturnRows(rows)
		req := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"ana@example.com","senha":"123"}`))
		rec := httptest.NewRecorder()
		Login(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("erro ao criar token", func(t *testing.T) {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatal(err)
		}
		defer db.Close()
		usarBancoMock(t, db)
		hash, _ := bcrypt.GenerateFromPassword([]byte("123"), bcrypt.DefaultCost)
		rows := sqlmock.NewRows([]string{"id", "senha"}).AddRow(1, string(hash))
		mock.ExpectQuery("select id, senha").WithArgs("ana@example.com").WillReturnRows(rows)

		original := criarToken
		criarToken = func(uint64) (string, error) { return "", errors.New("erro token") }
		t.Cleanup(func() { criarToken = original })

		req := httptest.NewRequest(http.MethodPost, "/login",
			strings.NewReader(`{"email":"ana@example.com","senha":"123"}`))
		rec := httptest.NewRecorder()
		Login(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("status = %d", rec.Code)
		}
	})
}
