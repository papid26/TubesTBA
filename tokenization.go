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
	for i := 0; i < len(a); i++ {
		if a[i] < 48 || a[i] > 57 {
			return false
		}
	}
	return true
}

func isLetter(a byte) bool {
	return (a >= 65 && a <= 90) || (a >= 97 && a <= 122)
}

func isVariable(a string) bool {
	if len(a) == 0 || !isLetter(a[0]) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ch := a[i]
		if !isLetter(ch) && !isInteger(string(ch)) && ch != '-' {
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