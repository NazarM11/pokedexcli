package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var scanner = bufio.NewScanner(os.Stdin)

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func repl(cfg *config) {
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := scanner.Text()
		data := cleanInput(text)
		if len(data) == 0 {
			continue
		}
		commandName := data[0]
		command, exists := getCommands()[commandName]
		args := data[1:]
		if exists {
			err := command.callback(cfg, args)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
