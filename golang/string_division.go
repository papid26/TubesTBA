package main

func splitString(teks string) []string {
	var arrStr []string
	teksNew := ""
	runes := []rune(teks)

	for x := 0; x < len(runes); x++ {
		ch := runes[x]
		chStr := string(ch)

		if ch == ' ' || ch == '\n' {
			if teksNew != "" {
				arrStr = append(arrStr, teksNew)
				teksNew = ""
			}
		} else if ch == '(' || ch == ')' || ch == ';' || ch == '{' || ch == '}' || ch == ',' {
			if teksNew != "" {
				arrStr = append(arrStr, teksNew)
			}
			arrStr = append(arrStr, chStr)
			teksNew = ""
		} else if ch == '<' || ch == '>' {
			if teksNew != "" && (x+1 >= len(runes) || runes[x+1] != '=') {
				arrStr = append(arrStr, teksNew)
				arrStr = append(arrStr, chStr)
				teksNew = ""
			} else {
				if teksNew != "" {
					arrStr = append(arrStr, teksNew)
				}
				teksNew = chStr
			}
		} else if ch == '=' {
			if teksNew == "<" || teksNew == ">" || teksNew == "=" {
				teksNew += chStr
				arrStr = append(arrStr, teksNew)
				teksNew = ""
			} else if x+1 < len(runes) && runes[x+1] == '=' {
				if teksNew != "" {
					arrStr = append(arrStr, teksNew)
				}
				teksNew = chStr
			} else {
				if teksNew != "" {
					arrStr = append(arrStr, teksNew)
				}
				arrStr = append(arrStr, chStr)
				teksNew = ""
			}
		} else if ch == '+' || ch == '-' || ch == '*' || ch == '/' || ch == '%' {
			if teksNew != "" {
				arrStr = append(arrStr, teksNew)
			}
			arrStr = append(arrStr, chStr)
			teksNew = ""
		} else {
			teksNew += chStr
		}
	}

	if teksNew != "" {
		arrStr = append(arrStr, teksNew)
	}

	return arrStr
}