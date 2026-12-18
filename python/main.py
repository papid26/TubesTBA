import tokenization
import contextfreeG
import stringDivision

with open("input.cpp", "r", encoding="utf-8") as file:
    isi_cpp = file.read()


print(isi_cpp)
# print(type(isi_cpp))

print("")
print("---------------------------")
print("---- Splitting String -----")
print("---------------------------")
print("")


for baris in isi_cpp:
    teks = baris.strip()
    Output = True
    arrStr = stringDivision.splitString(teks)
    arrToken = []

    if not teks:
        continue


    print(arrStr, "\n")

    for x in arrStr :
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