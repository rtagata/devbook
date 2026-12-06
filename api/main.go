package main

import (
	"api/api/src/config"
	"api/api/src/router"
	"fmt"
	"log"
	"net/http"
)

var (
	carregarConfig    = config.Carregar
	gerarRouter       = router.Gerar
	ouvirServidor     = http.ListenAndServe
	executarAplicacao = executar
	logFatal          = log.Fatal
)

func executar() error {
	carregarConfig()
	r := gerarRouter()
	fmt.Printf("Escutando na porta %d", config.Porta)
	return ouvirServidor(fmt.Sprintf(":%d", config.Porta), r)
}

func main() {
	if erro := executarAplicacao(); erro != nil {
		logFatal(erro)
	}
}
