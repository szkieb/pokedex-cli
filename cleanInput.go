package main

import (
	"strings"
)

// split input int words based on whitespace
// also lowercase and trim whitespace around words
func cleanInput(input string) []string {
	slicedInput := strings.Fields(strings.ToLower(input))
	return slicedInput
}
