package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	// REPL Read Eval Print Loop

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scan := scanner.Scan()
		if !scan {
			break
		}
		userText := scanner.Text()
		cleanedInput := cleanInput(userText)
		if len(cleanedInput) == 0 {
			break
		}
		fmt.Println("Your command was:", cleanedInput[0])
	}
}
