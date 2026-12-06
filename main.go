package main

import (
	"fmt"
	"strings"
)

var nama string

func main() {
	fmt.Print("Massukan nama kamu: ")
	fmt.Scan(&nama)
	if strings.ToLower(nama) == "primus" {
		fmt.Println("Selamat datang, Primus!")
	} else {
		fmt.Println("Maaf, kamu ditolak.")
	}
}
