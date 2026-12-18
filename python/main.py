import tokenization
import contextfreeG
import stringDivision


print("---------------------------")
print("---- Splitting String -----")
print("---------------------------")
print("")


with open("input.cpp", "r", encoding="utf-8") as file:
    
# print(isi_cpp)
# print(type(isi_cpp))

    for baris in file:
        teks = baris.strip()
        Output = True
        arrStr = stringDivision.splitString(teks)
        arrToken = []

        if not teks:
            continue

        print(teks)
        print(arrStr)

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

        contextfreeG.cfgPrintInfo(arrToken)

        print("")

