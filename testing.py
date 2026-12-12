print("---- Splitting String ----- \n")

teks = "total<=8 sedangkan biaya<2 tetapi baju yang dibutuhkan==8;"
arrStr = []
teksBaru = ""

for x in range(len(teks)):
    if teks[x] == " ":
        if teksBaru != "":  
            arrStr.append(teksBaru)
            teksBaru = ""

    elif teks[x] == "(" or teks[x] == ")" or teks[x] == ";" or teks[x] == "{" or teks[x] == "}":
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

print(arrStr)