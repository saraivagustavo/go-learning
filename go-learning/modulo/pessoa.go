package modulo

type Pessoa struct {
	nome string
}

func NewPessoa(nome string) *Pessoa {
	return &Pessoa{nome: nome}
}

func (pessoa *Pessoa) GetNome() string {
	return pessoa.nome
}

func (pessoa *Pessoa) SetNome(nome string) {
  	pessoa.nome = nome
}

func (pessoa *Pessoa) ToString() string {
	return "Pessoa: " + pessoa.nome
}
