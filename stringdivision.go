package main

import (
	"fmt"
	"os"
)

func main() {

	teks := ""
	var arrStr []string
	var arrToken []string
	teksBaru := ""
	output := true
	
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

	teks = teks + isiFile

	fmt.Println()
	fmt.Println("---------------------------")
	fmt.Println("---- Splitting String -----")
	fmt.Println("---------------------------")
	fmt.Println()

	

	for x := 0; x < len(teks); x++ {
		ch := string(teks[x])

		switch ch {
		case " ":
			if teksBaru != "" {
				arrStr = append(arrStr, teksBaru)
				teksBaru = ""
			}

		case "(", ")", ";", "{", "}", ",":
			if teksBaru != "" {
				arrStr = append(arrStr, teksBaru)
			}
			arrStr = append(arrStr, ch)
			teksBaru = ""

		case "<", ">":
			if teksBaru != "" {
				arrStr = append(arrStr, teksBaru)
			}
			if x+1 < len(teks) && teks[x+1] == '=' {
				teksBaru = ch
			} else {
				arrStr = append(arrStr, ch)
				teksBaru = ""
			}

		case "=":
			if teksBaru == "<" || teksBaru == ">" || teksBaru == "=" {
				teksBaru += ch
				arrStr = append(arrStr, teksBaru)
				teksBaru = ""
			} else if x+1 < len(teks) && teks[x+1] == '=' {
				if teksBaru != "" {
					arrStr = append(arrStr, teksBaru)
				}
				teksBaru = ch
			} else {
				if teksBaru != "" {
					arrStr = append(arrStr, teksBaru)
				}
				arrStr = append(arrStr, ch)
				teksBaru = ""
			}

		case "+", "-", "*", "/", "%":
			if teksBaru != "" {
				arrStr = append(arrStr, teksBaru)
			}
			arrStr = append(arrStr, ch)
			teksBaru = ""

		default:
			teksBaru += ch
		}
	}

	if teksBaru != "" {
		arrStr = append(arrStr, teksBaru)
	}

	fmt.Printf("%v\n\n", arrStr)

	for _, x := range arrStr {
		if isAssign(x) {
			arrToken = append(arrToken, "ASSIGN")
		} else if isComparison(x) {
			arrToken = append(arrToken, "REL_OP")
		} else if isArithmath(x) {
			arrToken = append(arrToken, "ARITH_OP")
		} else if delim, ok := isDelimeter(x); ok {
			arrToken = append(arrToken, delim)
		} else if isInteger(x) {
			arrToken = append(arrToken, "INT_LIT")
		} else if isVariable(x) {
			arrToken = append(arrToken, "VAR")
		} else if isAnomaly(x) {
			output = false
		}
	}

	if output {
		fmt.Println(arrToken)
	} else {
		fmt.Println("**** Syntax Error ****")
	}
}