import tokenization

with open("main.cpp", "r", encoding="utf-8") as file:
    isi_cpp = file.read()


print(isi_cpp)
print(type(isi_cpp))

print("")
print("---------------------------")
print("---- Splitting String -----")
print("---------------------------")
print("")

teks = isi_cpp
arrStr = []
arrToken = []
teksBaru = ""
Output = True

for x in range(len(teks)):
    y = teks[x -1]

    if teks[x] == " " or teks[x] == "\n":
        if teksBaru != "":  
            arrStr.append(teksBaru)
            teksBaru = ""

    elif teks[x] == "(" or teks[x] == ")" or teks[x] == ";" or teks[x] == "{" or teks[x] == "}" or teks[x] == ",":
        if teksBaru !="":
            arrStr.append(teksBaru)
            arrStr.append(teks[x])
            teksBaru = ""
        else :
            arrStr.append(teks[x])
            teksBaru = ""

    elif teks[x] == "<" or teks[x] == ">" :
        if teksBaru != "" and teks[x+1] != "=":
            arrStr.append(teksBaru)
            arrStr.append(teks[x])
            teksBaru = ""
        else :
            arrStr.append(teksBaru)
            teksBaru = "" + teks[x]
        
    elif teks[x] == "=" :
        if teksBaru == "<" or teksBaru == ">" or teksBaru == "=":
            teksBaru = teksBaru + teks[x]
            arrStr.append(teksBaru)
            teksBaru = ""
        elif teks[x + 1] == "=":
            arrStr.append(teksBaru)
            teksBaru = "" + teks[x]
        elif teksBaru !="":
            arrStr.append(teksBaru)
            arrStr.append(teks[x])
            teksBaru = ""
        else :
            arrStr.append(teks[x])
            teksBaru = ""
    
    elif teks[x] == "+" or teks[x] == "-" or teks[x] == "*" or teks[x] == "/" or teks[x] == "%" :
        if teksBaru !="":
            arrStr.append(teksBaru)
            arrStr.append(teks[x])
            teksBaru = ""
        else :
            arrStr.append(teks[x])
            teksBaru = ""

    else:
        teksBaru = teksBaru + teks[x]

if teksBaru != "":
    arrStr.append(teksBaru)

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