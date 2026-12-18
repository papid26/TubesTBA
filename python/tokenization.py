def isArithmath(a):
    if a == "+" or a == "-" or a == "/" or a == "*" or a == "%":
        return True
    else:
        return False

def isAssign(a):
    if a != "=":
        return False
    return True

def isComparison(a):
    if a == "==" or a == "<=" or a == ">=" or a == "<" or a == ">":
        return True
    else :
        return False

def isInteger(a):
    for x in a:
        if not(ord(x) >= 48 and ord(x) <= 57):
            return False
    return True

def isLetter(a):
    if not(65 <= ord(a) <= 90 or 97 <= ord(a) <= 122):    
        return False
    else :
        return True

def isVariable(a):
    if isLetter(a[0]) == False:
        return False
    for x in a:
        if isLetter(x) == False and isInteger(x) == False and x != "-":
            return False    
    return True

def isDelimeter(a):
    if a == "(":
        return("LPAREN")
    elif a == ")":
        return("RPAREN")
    elif a == "{":
        return("LBRACE")
    elif a == "}":
        return("RBRACE")
    elif a == ",":
        return("COMMA")
    elif a == ";":
        return("SEMI")
    else:
        return False

def isAnomaly(a):
    if isInteger(a) ==False and isVariable(a) == False and bool(isDelimeter(a)) == False and isArithmath(a) == False and isAssign(a) == False and isComparison(a) == False:
        return True