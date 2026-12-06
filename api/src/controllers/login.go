package controllers

import (
	"api/api/src/autenticacao"
	"api/api/src/banco"
	"api/api/src/modelos"
	"api/api/src/repositorios"
	"api/api/src/seguranca"
	"encoding/json"
	"io"
	"net/http"
)

var criarToken = autenticacao.CriarToken

// Login é responsavel por autenticar um usuario na API
func Login(w http.ResponseWriter, r *http.Request) {
	corpoRequisicao, erro := io.ReadAll(r.Body)
	if erro != nil {
		http.Error(w, erro.Error(), http.StatusUnprocessableEntity)
		return
	}

	var usuario modelos.Usuario
	if erro = json.Unmarshal(corpoRequisicao, &usuario); erro != nil {
		http.Error(w, erro.Error(), http.StatusBadRequest)
		return
	}

	db, erro := banco.Conectar()
	if erro != nil {
		http.Error(w, erro.Error(), http.StatusInternalServerError)
		return
	}
	defer db.Close()

	repositorio := repositorios.NovoRepositorioDeUsuarios(db)
	usuarioSalvoNoBanco, erro := repositorio.BuscarPorEmail(usuario.Email)
	if erro != nil {
		http.Error(w, erro.Error(), http.StatusNotFound)
		return
	}

	if erro = seguranca.VerificarSenha(usuarioSalvoNoBanco.Senha, usuario.Senha); erro != nil {
		http.Error(w, erro.Error(), http.StatusUnauthorized)
		return
	}

	token, erro := criarToken(usuarioSalvoNoBanco.ID)
	if erro != nil {
		http.Error(w, erro.Error(), http.StatusInternalServerError)
		return
	}

	w.Write([]byte(token))

	// 	w.Header().Set("Content-Type", "application/json")
	// 	json.NewEncoder(w).Encode(map[string]string{"token": token})
}
