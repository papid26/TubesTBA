print("Splitting String")

teks = input("String: ")
arrStr = []
teksBaru = ""

for x in range(len(teks)):
    if teks[x] == " ":
        if teksBaru != "":  
            arrStr.append(teksBaru)
            teksBaru = ""

        
    else:
        teksBaru = teksBaru + teks[x]

if teksBaru != "":
    arrStr.append(teksBaru)

print(arrStr)