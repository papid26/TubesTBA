def isInteger(a):
    for x in a:
        if not(ord(x) >= 48 and ord(x) <= 57):
            return False
    return True

def isLetter(a):
    if not(90 <= ord(a) >= 65 or 122 <= ord(a) >= 97):    
        return False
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
