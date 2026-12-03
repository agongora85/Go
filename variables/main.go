package main

import "fmt"

func main() {
	var a byte = 'a' // Asignar el valor decimal 97 (equivalente a "a" en ASCII)
	var r rune = '❤'
	fmt.Println(a)

	s := "hola"       // Crear una cadena de texto
	fmt.Println(s[0]) // Imprimir el valor del primer byte de la cadena s
	fmt.Println("Hola Mundo")
	fmt.Println(r)
}
