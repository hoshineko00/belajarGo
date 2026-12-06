package main

import "fmt"

var nama string

func main() {
	fmt.Print("Nama pertama: ")
	fmt.Scanln(&nama)

	fmt.Println("Isi nama sekarang:", nama)

	fmt.Print("Nama kedua: ")
	fmt.Scanln(&nama)

	fmt.Println("Isi nama sekarang:", nama)
}
