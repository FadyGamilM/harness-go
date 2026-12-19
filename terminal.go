package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var stdin = bufio.NewScanner(os.Stdin)

// prompt returns the trimmed line; ok is false on Ctrl-D / end of input.
func prompt() (string, bool) {
	fmt.Print("\n(you) > ")
	ok := stdin.Scan()
	return strings.TrimSpace(stdin.Text()), ok
}

// confirm asks a yes/no question; anything but y/yes (or end of input) is a no.
func confirm(question string) bool {
	fmt.Printf("\n%s [y/N] ", question)
	stdin.Scan()
	answer := strings.ToLower(strings.TrimSpace(stdin.Text()))
	return answer == "y" || answer == "yes"
}
