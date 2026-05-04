package main

import "fmt"

func main(){
	var Kelvim int = 373
	var response int

	fmt.Println("Vamos converter o ponto de ebulição da água de Kelvim para celcius:")
	fmt.Println("O ponto de ebulição da agua em Kelvim é 373k")

	response = Kelvim - 273

	fmt.Printf("O valor do ponto de ebulição em graus kelvim convertido para celcius é : %d", response)
}