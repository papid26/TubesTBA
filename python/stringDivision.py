def splitString(teks):
    arrStr = []    
    teksNew = ""

    for x in range(len(teks)):
        
        if teks[x] == " " or teks[x] == "\n":
            if teksNew != "":  
                arrStr.append(teksNew)
                teksNew = ""

        elif teks[x] == "(" or teks[x] == ")" or teks[x] == ";" or teks[x] == "{" or teks[x] == "}" or teks[x] == ",":
            if teksNew !="":
                arrStr.append(teksNew)
                arrStr.append(teks[x])
                teksNew = ""
            else :
                arrStr.append(teks[x])
                teksNew = ""

        elif teks[x] == "<" or teks[x] == ">" :
            if teksNew != "" and teks[x+1] != "=":
                arrStr.append(teksNew)
                arrStr.append(teks[x])
                teksNew = ""
            else :
                arrStr.append(teksNew)
                teksNew = "" + teks[x]
            
        elif teks[x] == "=" :
            if teksNew == "<" or teksNew == ">" or teksNew == "=":
                teksNew = teksNew + teks[x]
                arrStr.append(teksNew)
                teksNew = ""
            elif x + 1 < len(teks) and teks[x + 1] == "=":
                arrStr.append(teksNew)
                teksNew = "" + teks[x]
            elif teksNew !="":
                arrStr.append(teksNew)
                arrStr.append(teks[x])
                teksNew = ""
            else :
                arrStr.append(teks[x])
                teksNew = ""
        
        elif teks[x] == "+" or teks[x] == "-" or teks[x] == "*" or teks[x] == "/" or teks[x] == "%" :
            if teksNew !="":
                arrStr.append(teksNew)
                arrStr.append(teks[x])
                teksNew = ""
            else :
                arrStr.append(teks[x])
                teksNew = ""

        else:
            teksNew = teksNew + teks[x]
    

    if teksNew != "":
        arrStr.append(teksNew)
    
    return arrStr