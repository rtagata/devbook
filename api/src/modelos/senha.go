package modelos

// Senha representa o modelo de senha para atualizacao de senha
type Senha struct {
	Nova  string `json:"nova,omitempty"`
	Atual string `json:"atual,omitempty"`
}
