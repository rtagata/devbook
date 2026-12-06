package banco

import (
	"api/api/src/config"
	"database/sql"

	_ "github.com/go-sql-driver/mysql" // Driver
)

var Conectar = conectar
var abrir = sql.Open

func conectar() (*sql.DB, error) {
	db, erro := abrir("mysql", config.StringConexaoBanco)
	if erro != nil {
		return nil, erro
	}

	if erro = db.Ping(); erro != nil {
		db.Close()
		return nil, erro
	}

	return db, nil
}
