package asciiart

import "fmt"

func ErrorMsg(){
	fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
	fmt.Println("EX: go run . --output=<fileName.txt> something standard")
}