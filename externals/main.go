package main

import (
	"fmt"
	"github.com/badoux/checkmail"
)

func main(){
	email := "guilhermeltsouza@gmail.com"
	err := checkmail.ValidateFormat(email)
	if(err != nil){
		fmt.Println("Email inválido!")
	} else {
		fmt.Println("Email válido!")
	}
}
