package main

import (
	"estudando/modulo"
	"fmt"
)

func main() {
	fmt.Println("Hello, World!")
	modulo.Fulano()
	modulo.Novafuncao()

	// variavel := modulo.NewPessoa("Gustavo")
	var variavel *modulo.Pessoa = modulo.NewPessoa("Gustavo")
	fmt.Println(variavel.ToString()) 

}
