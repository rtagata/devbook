package config

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

var (
	//StringConexaoBanco = "root:root@tcp(localhost:3306)/devbook?parseTime=true"
	StringConexaoBanco = ""

	//Porta onde a API vai estar rodando
	Porta = 0

	//SecretKey é a chave secreta usada para assinar o token JWT
	SecretKey []byte
)

// Carregar vai iniciarlizar as variaveis de ambeiente
func Carregar() {
	var erro error

	if erro = godotenv.Load(); erro != nil {
		log.Printf("Erro ao carregar variaveis de ambiente: %s", erro)
	}

	Porta, erro = strconv.Atoi(os.Getenv("API_PORT"))
	if erro != nil {
		Porta = 9000
	}

	StringConexaoBanco = fmt.Sprintf("%s:%s@/%s?charset=utf8&parseTime=True&loc=Local",
		os.Getenv("DB_USUARIO"), os.Getenv("DB_SENHA"), os.Getenv("DB_NOME"))

	SecretKey = []byte(os.Getenv("SECRET_KEY"))

}
