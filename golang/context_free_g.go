package main

import "fmt"

func cfgOperation(arr []string) bool {
	for x := 0; x < len(arr); x++ {
		if arr[x] == "ARITH_OP" {
			if x > 0 && x+1 < len(arr) && arr[x+1] == "INT_LIT" && arr[x-1] == "INT_LIT" {
				return true
			}
			return false
		}
	}
	return true
}

func cfgAssignation(arr []string) bool {
	for x := 0; x < len(arr); x++ {
		if arr[x] == "ASSIGN" {
			if x > 0 && x+1 < len(arr) && arr[x-1] == "VAR" {
				if arr[x+1] == "INT_LIT" || arr[x+1] == "VAR" || arr[x+1] == "LPAREN" {
					return true
				}
			}
			return false
		}
	}
	return true
}

func cfgComparation(arr []string) bool {
	for x := 0; x < len(arr); x++ {
		if arr[x] == "REL_OP" {
			if x > 0 && x+1 < len(arr) && arr[x-1] == "INT_LIT" && arr[x+1] == "INT_LIT" {
				return true
			}
			return false
		}
	}
	return true
}

func cfgInteger(arr []string) bool {
	for x := 0; x < len(arr); x++ {
		if arr[x] == "INT_LIT" {
			if x+1 < len(arr) && (arr[x+1] == "VAR" || arr[x+1] == "INT_LIT" || arr[x+1] == "LPAREN") {
				return false
			}
			return true
		}
	}
	return true
}

func cfglastLine(arr []string) bool {
	if len(arr) == 0 {
		return false
	}
	return arr[len(arr)-1] == "SEMI"
}

func cfgAparentice(arr []string) bool {
	depth := 0
	for _, x := range arr {
		if x == "LPAREN" {
			depth++
		} else if x == "RPAREN" {
			if depth == 0 {
				return false
			}
			depth--
		}
	}
	return depth == 0
}

func cfgDetection(arr []string) bool {
	if !cfgAssignation(arr) {
		return false
	}
	if !cfgComparation(arr) {
		return false
	}
	if !cfgInteger(arr) {
		return false
	}
	if !cfgOperation(arr) {
		return false
	}
	if !cfglastLine(arr) {
		return false
	}
	if !cfgAparentice(arr) {
		return false
	}
	return true
}

func cfgPrintInfo(arr []string) {
	fmt.Println("CHECKING ASSIGNATION:", cfgAssignation(arr))
	fmt.Println("CHECKING COMPARATION:", cfgComparation(arr))
	fmt.Println("CHECKING INTEGER:", cfgInteger(arr))
	fmt.Println("CHECKING OPERATION:", cfgOperation(arr))
	fmt.Println("CHECKING APARENTICE:", cfgAparentice(arr))
	fmt.Println("CHECKING ALL REQUIREMENTS:", cfgDetection(arr))

	if cfgDetection(arr) {
		fmt.Println("---------------")
		fmt.Println("   ACCEPTED    ")
		fmt.Println("---------------")
	} else {
		fmt.Println("---------------")
		fmt.Println("    INVALID    ")
		fmt.Println("---------------")
	}
}