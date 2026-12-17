
arrI = ['VAR', 'VAR', 'ASSIGN', 'LPAREN', 'INT_LIT', 'ARITH_OP', 'INT_LIT', 'RPAREN', 'ARITH_OP', 'INT_LIT', 'SEMI']

def cfgOperation(arr):
    
    for x in range(len(arr)):
        if arr[x] == "ARITH_OP":
            if arr[x+1] == "INT_LIT" and arr[x-1] == "INT_LIT":
                return True
            else:
                return False



def cfgAssignation(arr):

    for x in range(len(arr)):
        if arr[x] == "ASSIGN":
            if arr[x-1] == "VAR" and arr[x+1] == "INT_LIT":
                return True
            elif arr[x-1] == "VAR" and arr[x+1] == "VAR":
                return True
            elif arr[x-1] == "VAR" and arr[x+1] == "LPAREN":
                return True
            else:
                return False



def cfgComparation(arr):
    for x in range(len(arr)):
        if arr[x] == "REL_OP":
            if arr[x-1] == "INT_LIT" and arr[x+1] == "INT_LIT":
                return True
            elif arr[x-1] == "INT_LIT" and arr[x+1] == "INT LIT":
                return True
            else:
                return False



def cfgInteger(arr):
    for x in range(len(arr)):
        if arr[x] == "INT_LIT":
            if arr[x+1] == "VAR" or arr[x+1] == "INT_LIT" or arr[x+1] =="LPAREN":
                return False
            else:
                return True
            

            
def cfglastLine(arr):
    if arr[len(arr)-1] == "SEMI":
        return True
    else:
        return False



def cfgDetecttion(arr):
    if cfgAssignation(arr) == False:
        return False
    if cfgComparation(arr) == False:
        return False
    if cfgInteger(arr) == False:
        return False
    if cfgOperation(arr) == False:
        return False
    if cfglastLine(arr) == False:
        return False
    return True

# print(cfgAssignation(arrI))
# print(cfgComparation(arrI))
# print(cfgInteger(arrI))
# print(cfgOperation(arrI))

print(cfgDetecttion(arrI))
