def isInteger(a):
    for x in a:
        if not(ord(x) >= 48 and ord(x) <= 57):
            return False
    return True