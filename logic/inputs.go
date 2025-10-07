package logic

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

type Bab struct {
	Help  bool
	Max   int
	Start string
	Pref  int
}

func Flags() Bab {
	helpFlag := flag.Bool("help", false, "Prints help")
	maxFlag := flag.Int("w", 100, "Number of maximum words")
	startFlag := flag.String("p", "", "Starting prefix")
	prefFlag := flag.Int("l", 2, "Prefix length")

	flag.Parse()

	if *helpFlag {
		fmt.Println(`Markov Chain text generator.

		Usage:
		  markovchain [-w <N>] [-p <S>] [-l <N>]
		  markovchain --help
		
		Options:
		  --help  Show this screen.
		  -w N    Number of maximum words
		  -p S    Starting prefix
		  -l N    Prefix length`)
		os.Exit(0)
	}

	if *maxFlag > 10000 || *maxFlag <= 0 {
		fmt.Fprintln(os.Stderr, "Error: -w must be between 0 and 10,000")
		os.Exit(1)
	}

	if *prefFlag > 5 || *prefFlag < 1 {
		fmt.Fprintln(os.Stderr, "Error: -l must be between 1 and 5")
		os.Exit(1)
	}

	if *startFlag != "" {
		words := strings.Fields(*startFlag)
		if len(words) != *prefFlag {
			fmt.Fprintln(os.Stderr, "Error: the word count in the prefix doesn't match with the lenght of it")
			os.Exit(1)
		}
	}
	return Bab{
		Help:  *helpFlag,
		Max:   *maxFlag,
		Start: *startFlag,
		Pref:  *prefFlag,
	}
}

func Input() ([]string, error) {
	stat, _ := os.Stdin.Stat()
	if (stat.Mode()&os.ModeCharDevice) != 0 && len(os.Args) == 1 {
		fmt.Fprintln(os.Stderr, "no input provided")
		os.Exit(1)
	}
	var words []string
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		lines := scanner.Text()
		words = append(words, strings.Fields(lines)...)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading from stdin: %w", err)
	}

	return words, nil
}
