package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("---------------------------")
	fmt.Println("---- Splitting String -----")
	fmt.Println("---------------------------")
	fmt.Println("")

	file, err := os.Open("main.cpp")
	if err != nil {
		fmt.Println("Gagal membuka file:", err)
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		teks := strings.TrimSpace(scanner.Text())
		if teks == "" {
			continue
		}

		output := true
		arrStr := splitString(teks)
		var arrToken []string

		fmt.Println(teks)
		fmt.Println(arrStr)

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

		cfgPrintInfo(arrToken)
		fmt.Println("")
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error saat membaca file:", err)
	}
}