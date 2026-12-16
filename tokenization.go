package tokenization 
func IsArithmath(a string) bool {
	return a == "+" || a == "-" || a == "/" || a == "*" || a == "%"
} 

func IsAssign(a string) bool {
	return a == "=" 
} 

func IsComparison(a string) bool {
	return a == "==" || a == "<=" || a == ">=" || a == "<" || a == ">" 
} 

func IsInteger(a string) bool { 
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

func IsLetter(a byte) bool { 
	return (a >= 65 && a <= 90) || (a >= 97 && a <= 122) 
} 

func IsVariable(a string) bool { 
	if len(a) == 0 || !IsLetter(a[0]) { 
		return false 
	} 
	for i := 0; i < len(a); i++ { 
		if !IsLetter(a[i]) && !IsInteger(string(a[i])) && a[i] != '-' { 
			return false 
		} 
	} 
	return true
} 

func IsDelimeter(a string) (string, bool) { 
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
		return "", false } 
}

func IsAnomaly(a string) bool {
	_, isDelim := IsDelimeter(a) 
	return !IsInteger(a) && !IsVariable(a) && !isDelim && !IsArithmath(a) && !IsAssign(a) && !IsComparison(a) 
}