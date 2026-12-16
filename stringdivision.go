package main 
import ( "fmt" "string-tokenization/tokenization" ) 
func main() { 
	fmt.Println("---- Splitting String ----- \\n") 
	teks := "total&lt;=8888 ,sedangkan biaya&lt;2-1 tetapi halo=5\*6 (dibutuhkan==8) tetapi saya = 5+2 halo;" 
	var arrStr []string 
	var arrToken []string 
	teksBaru := "" 
	output := true 
	
	
	for x := 0; x &lt; len(teks); x++ { 
		ch := string(teks[x]) 
		if ch == " " { 
			if teksBaru != "" { 
				arrStr = append(arrStr, teksBaru) teksBaru = "" 
			} 
		} else if ch == "(" || ch == ")" || ch == ";" || ch == "{" || ch == "}" || ch == "," { 
			if teksBaru != "" { 
				arrStr = append(arrStr, teksBaru) 
				arrStr = append(arrStr, ch) 
				teksBaru = "" 
			} else { 
				arrStr = append(arrStr, ch) 
				teksBaru = "" 
			} 
		} else if ch == "&lt;" || ch == "&gt;" { 
			if teksBaru != "" &amp;&amp; x+1 &lt; len(teks) &amp;&amp; teks[x+1] != '=' { 
				arrStr = append(arrStr, teksBaru) 
				arrStr = append(arrStr, ch) 
				teksBaru = "" 
			} else { 
				if teksBaru != "" {
					arrStr = append(arrStr, teksBaru) 
				} 
				teksBaru = ch 
			} 
		} else if ch == "=" { 
			if teksBaru == "&lt;" || teksBaru == "&gt;" || teksBaru == "=" { 
				teksBaru = teksBaru + ch 
				arrStr = append(arrStr, teksBaru) 
				teksBaru = "" 
			} else if x+1 &lt; len(teks) &amp;&amp; teks[x+1] == '=' { 
				if teksBaru != "" { 
					arrStr = append(arrStr, teksBaru) 
				} teksBaru = ch 
			} else if teksBaru != "" { 
				arrStr = append(arrStr, teksBaru) 
				arrStr = append(arrStr, ch) teksBaru = "" 
			} else { 
				arrStr = append(arrStr, ch) teksBaru = "" 
			} 
		} else if ch == "+" || ch == "-" || ch == "\*" || ch == "/" || ch == "%" { 
			if teksBaru != "" { 
				arrStr = append(arrStr, teksBaru) 
				arrStr = append(arrStr, ch) 
				teksBaru = "" 
			} else { 
				arrStr = append(arrStr, ch) 
				teksBaru = "" 
			} 
		} else { 
			teksBaru = teksBaru + ch 
		} 
	} 
	
	if teksBaru != "" { 
		arrStr = append(arrStr, teksBaru) } fmt.Println(arrStr, "\\n") for \_, x := range arrStr { if tokenization.IsAssign(x) { arrToken = append(arrToken, "ASSIGN") } else if tokenization.IsComparison(x) { arrToken = append(arrToken, "REL\_OP") } else if tokenization.IsArithmath(x) { arrToken = append(arrToken, "ARITH\_OP") } else if x == "(" || x == ")" || x == ";" || x == "{" || x == "}" || x == "," { delim, \_ := tokenization.IsDelimeter(x) arrToken = append(arrToken, delim) } else if tokenization.IsInteger(x) { arrToken = append(arrToken, "INT\_LIT") } else if tokenization.IsVariable(x) { arrToken = append(arrToken, "VAR") } else if tokenization.IsAnomaly(x) { output = false } } if output { fmt.Println(arrToken) } else { fmt.Println("**** Syntax Error ****") } }