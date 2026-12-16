import tokenization

print("---- Splitting String ----- \n")

teks = "total<=8888 ,sedangkan biaya<2-1 tetapi halo=5*6 (dibutuhkan==8) tetapi saya = 5+2 halo;"
arrStr = []
arrToken = []
teksBaru = ""
Output = True

for x in range(len(teks)):
    if teks[x] == " ":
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