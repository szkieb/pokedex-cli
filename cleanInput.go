package main

import (
	"strings"
)

// split input int words based on whitespace
// also lowercase and trim whitespace around words
func cleanInput(input string) []string {
	slicedInput := strings.Split(input, " ")
	var normalizedSlices []string
	for i := range slicedInput {
		trimmed := strings.TrimSpace(slicedInput[i])
		if len(trimmed) > 0 {
			normalizedSlices = append(normalizedSlices, strings.ToLower(trimmed))
		}
	}
	return normalizedSlices
}
