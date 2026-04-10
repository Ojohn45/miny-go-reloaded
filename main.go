package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("use: go run . input.txt output.txt")
		return
	}

	inputfile := os.Args[1]
	outputfile := os.Args[2]

	data, err := os.ReadFile(inputfile)
	if err != nil {
		fmt.Println("Erro file:", err)
		return 
	}

	input := string(data)
	output := ToUpper(input)
	output = ToLower(output)
	output = changemul(output)
	output = punc(output)
	output = article(output)

	file := os.WriteFile(outputfile, []byte(output), 0644)
	if err != nil {
		fmt.Println("There is no output", file)
		return
	}

	fmt.Println("Text formatted efficiently!")
}