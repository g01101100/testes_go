package main

import (
	"fmt"
	"testes/go/utils/math"
)

var nome string

func main(){
	const numero01 = 10
	const numero02 = 2

	nome = "matheus"
	fmt.Println("olha as conta ai,",nome) 

	fmt.Printf("%d + %d = %d\n",numero01, numero02, math.Soma(numero01, numero02))
	fmt.Printf("%d - %d = %d\n",numero01,numero02,math.Subtracao(numero01, numero02))
	fmt.Printf("%d * %d = %d\n",numero01,numero02,math.Multiplicacao(numero01, numero02))
	fmt.Printf("%d / %d = %d\n",numero01,numero02,math.Divisao(numero01, numero02))
}
