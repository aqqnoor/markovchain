package main

import (
	"fmt"
	"os"
	"strings"

	. "markov-chain/logic"
)

func main() {
	flagi := Flags()

	lines, err := Input()
	if err != nil {
		fmt.Println("Error:", err)
	}

	if len(lines) < flagi.Pref {
		fmt.Fprintln(os.Stderr, "Error: input text is too short for the prefix length")
		os.Exit(1)
	}

	if flagi.Start == "" {
		flagi.Start = strings.Join(lines[:flagi.Pref], " ")
	}

	myMap := MakeChain(lines, flagi.Pref)

	text := GenerateText(myMap, flagi.Start, flagi.Max)
	fmt.Println(text)
}
