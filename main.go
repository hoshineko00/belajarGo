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
		for i := 1; i <= 5; i++ {
			fmt.Print(i, " ")
		}
		fmt.Println()
		fmt.Println("BINGO!")
	} else {
		fmt.Println("Maaf, kamu ditolak.")
	}
}
