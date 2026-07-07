package main

import (
	"strings"
)

func process(s string) string {
	words := strings.Split(s, "\n")
	for i := 0; i < len(words); i++ {
		words[i] = HexAndBin(words[i])
		words[i] = Punc(words[i])
		words[i] = Article(words[i])
	}
	return strings.Join(words, "\n")
}
