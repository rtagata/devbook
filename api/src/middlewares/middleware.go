package middlewares

import (
	"api/api/src/autenticacao"
	"api/api/src/respostas"
	"fmt"
	"net/http"
)

// Logger escreve informacoes da requisicao no terminal, como metodo, URI e host
func Logger(proximaFuncao http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("\n %s %s %s", r.Method, r.RequestURI, r.Host)
		proximaFuncao(w, r)
	}
}

// Autenticar verifica se o usuario fazendo a autenticação é valido, caso seja, ele permite que a requisicao prossiga para o proximo handler
func Autenticar(proximaFuncao http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if erro := autenticacao.ValidarToken(r); erro != nil {
			respostas.Erro(w, http.StatusUnauthorized, erro)
			return
		}
		proximaFuncao(w, r)
	}
}
