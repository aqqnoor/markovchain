package logic

import (
	"fmt"
	"math/rand"
	"os"
	"strings"
	"time"
)

func MakeChain(s []string, prefLen int) map[string][]string {
	chain := make(map[string][]string)

	if len(s) < prefLen {
		return chain
	}

	for i := 0; i <= len(s)-prefLen-1; i++ {
		prefix := strings.Join(s[i:i+prefLen], " ")

		suffix := s[i+prefLen]
		chain[prefix] = append(chain[prefix], suffix)
	}
	return chain
}

func GenerateText(chain map[string][]string, startPref string, numWords int) string {
	if _, exists := chain[startPref]; !exists {
		fmt.Fprintln(os.Stderr, "No such prefix in this text")
		os.Exit(1)
	}

	result := strings.Fields(startPref)
	currentPref := startPref

	gen := rand.New(rand.NewSource(time.Now().UnixNano()))

	for len(result) < numWords {
		suffix := chain[currentPref]
		if len(suffix) == 0 {
			break
		}

		nextWord := suffix[gen.Intn(len(suffix))]

		result = append(result, nextWord)

		words := strings.Fields(currentPref)
		words = append(words[1:], nextWord)
		currentPref = strings.Join(words, " ")
	}

	if len(result) > numWords {
		result = result[:numWords]
	}

	return strings.Join(result, " ")
}
