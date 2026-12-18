package main

import (
	"fmt"
	"os"
)

func main(){
	if len(os.Args) < 2 {
		fmt.Println("Cara pakai: go run . path/to/input.cpp")
		return
	}
	filePath := os.Args[1]

	// Membaca seluruh isi file (hasilnya bertipe []byte)
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Gagal membaca file: %v\n", err)
		return
	}

	// Mengubah []byte menjadi string dan menyimpannya di variabel
	isiFile := string(data)

	// Tes cetak untuk memastikan isi file sudah masuk ke variabel
	fmt.Println(isiFile)
	fmt.Printf("Tipe isiFile: %T\n", isiFile)
	fmt.Println()
}