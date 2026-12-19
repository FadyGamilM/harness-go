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
