package main

import (
	"strings"
	"bufio"
	"os"
	"fmt"
)

var scanner = bufio.NewScanner(os.Stdin)

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func repl() {
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan() 
		text := scanner.Text()
		data := cleanInput(text)
		if len(data) == 0 {
    		continue
		}
		fmt.Printf("Your command was: %s\n", data[0])
	}
}

