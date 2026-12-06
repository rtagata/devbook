package banco

import (
	"api/api/src/config"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestConectar(t *testing.T) {
	originalAbrir := abrir
	t.Cleanup(func() { abrir = originalAbrir })
	config.StringConexaoBanco = "mock"

	t.Run("sucesso", func(t *testing.T) {
		db, mock, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
		if err != nil {
			t.Fatal(err)
		}
		mock.ExpectPing()
		abrir = func(driverName, dataSourceName string) (*sql.DB, error) {
			if driverName != "mysql" || dataSourceName != "mock" {
				t.Fatalf("abrir recebeu %q, %q", driverName, dataSourceName)
			}
			return db, nil
		}
		conectado, err := conectar()
		if err != nil || conectado != db {
			t.Fatalf("conectar() = %v, %v", conectado, err)
		}
		db.Close()
	})

	t.Run("erro ao abrir", func(t *testing.T) {
		abrir = func(string, string) (*sql.DB, error) {
			return nil, errors.New("open")
		}
		if _, err := conectar(); err == nil {
			t.Fatal("conectar() deveria falhar")
		}
	})

	t.Run("erro no ping", func(t *testing.T) {
		db, _, err := sqlmock.New(sqlmock.MonitorPingsOption(true))
		if err != nil {
			t.Fatal(err)
		}
		abrir = func(string, string) (*sql.DB, error) {
			return db, nil
		}
		if _, err := conectar(); err == nil {
			t.Fatal("conectar() deveria falhar")
		}
	})
}
