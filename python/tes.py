import tokenization
import stringDivision

halo = "Halo namaku rafidh"
arrHalo = stringDivision.splitString(halo)
arrToken = []
Output = True

print(arrHalo)

for x in arrHalo :
    if tokenization.isAssign(x) == True :
        arrToken.append("ASSIGN")
    elif tokenization.isComparison(x) == True:
        arrToken.append("REL_OP")
    elif tokenization.isArithmath(x) == True:
        arrToken.append("ARITH_OP")
    elif x == "(" or x == ")" or x == ";" or x == "{" or x == "}" or x == ",":
        arrToken.append(tokenization.isDelimeter(x))
    elif tokenization.isInteger(x) == True :
        arrToken.append("INT_LIT")
    elif tokenization.isVariable(x) == True :
        arrToken.append("VAR")
    elif tokenization.isAnomaly(x) == True :
        Output = False

if Output == True:
    print(arrToken)
else:
    print("**** Syntax Error ****")
