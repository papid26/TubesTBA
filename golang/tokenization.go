package main

func isArithmath(a string) bool {
	return a == "+" || a == "-" || a == "/" || a == "*" || a == "%"
}

func isAssign(a string) bool {
	return a == "="
}

func isComparison(a string) bool {
	return a == "==" || a == "<=" || a == ">=" || a == "<" || a == ">"
}

func isInteger(a string) bool {
	if len(a) == 0 {
		return false
	}
	for _, x := range a {
		if !(x >= 48 && x <= 57) {
			return false
		}
	}
	return true
}

func isLetter(a string) bool {
	runes := []rune(a)
	if len(runes) != 1 {
		return false
	}
	r := runes[0]
	return (r >= 65 && r <= 90) || (r >= 97 && r <= 122)
}

func isVariable(a string) bool {
	runes := []rune(a)
	if len(runes) == 0 || !isLetter(string(runes[0])) {
		return false
	}
	for _, x := range runes {
		ch := string(x)
		if !isLetter(ch) && !isInteger(ch) && x != '-' {
			return false
		}
	}
	return true
}

func isDelimeter(a string) (string, bool) {
	switch a {
	case "(":
		return "LPAREN", true
	case ")":
		return "RPAREN", true
	case "{":
		return "LBRACE", true
	case "}":
		return "RBRACE", true
	case ",":
		return "COMMA", true
	case ";":
		return "SEMI", true
	default:
		return "", false
	}
}

func isAnomaly(a string) bool {
	_, isDelim := isDelimeter(a)
	return !isInteger(a) && !isVariable(a) && !isDelim && !isArithmath(a) && !isAssign(a) && !isComparison(a)
}