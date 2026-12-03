package main

import (
	"fmt"
)

func main() {
	const inputFilePath string = "./input.txt"
	fmt.Println("Input file at ", inputFilePath)
	fmt.Println("Getting file contents...")
	inputFileContent := getInput(inputFilePath)
	fmt.Println("Got file content \" ", inputFileContent[20], "...\"")
	fmt.Println("Now Parsing...")
	parsedInput := parseContent(inputFileContent)
	fmt.Println("Parsed Content \" ", parsedInput[20], "...\"")
	fmt.Println("RUNNING SOLUTION")
	result := runSolution(parsedInput)
	fmt.Println("RESULT==", result)
}

func checkErr(e error) {
	if e != nil {
		panic(e)
	}
}
