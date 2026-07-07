package main

import (
	"strings"
)

func Article(s string) string {
	w := strings.Fields(s)
	vowel := "aeiouhAEIOUH"
	for i := 0; i < len(w); i++ {
		if w[i] == "a" || w[i] == "A" {
			next := w[i+1]
			first := rune(next[0])
			if strings.ContainsRune(vowel, first) {
				if w[i] == "a" {
					w[i] = "an"
				} else {
					w[i] = "An"
				}
			}
		}
	}
	return strings.Join(w, " ")
}
