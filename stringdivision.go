package main

import "fmt"

func main() {
	fmt.Print("---- Splitting String -----\n\n")

	teks := "total<=8888 ,sedangkan biaya<2-1 tetapi halo=5*6 (dibutuhkan==8) tetapi saya = 5+2 halo;"
	var arrStr []string
	var arrToken []string
	teksBaru := ""
	output := true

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