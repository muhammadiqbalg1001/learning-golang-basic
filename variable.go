package main

import "fmt"

func main() {
	// var lastName string = "Iqbal"
	// const firstName = "Muhammad"

	// firstName = "Muh"
	// lastName = "Bale"

	// var umur uint8 = 25
	// var ipk = 3.28
	// var lulusan = true

	var numberA int = 4
	var numberB *int = &numberA
	*numberB = 8

	fmt.Println(numberB, " ", numberA)
}