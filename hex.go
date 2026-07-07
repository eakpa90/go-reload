package main

import (
	"strconv"
	"strings"
)

func HexAndBin(s string) string {
	words := strings.Fields(s)
	for i := 0; i < len(words); i++ {
		if words[i] == "(hex)" {
			hex, _ := strconv.ParseInt(words[i-1], 16, 64)
			words[i-1] = strconv.FormatInt(hex, 10)
			words = append(words[:i], words[i+1:]...)
			i--

		}
		if words[i] == "(bin)" {
			bin, _ := strconv.ParseInt(words[i-1], 2, 64)
			words[i-1] = strconv.FormatInt(bin, 10)
			words = append(words[:i], words[i+1:]...)
			i--
		}
		if words[i] == "(up)" {
			words[i-1] = strings.ToUpper(words[i-1])
			words = append(words[:i], words[i+1:]...)
			i--
		}
		if words[i] == "(low)" {
			words[i-1] = strings.ToLower(words[i-1])
			words = append(words[:i], words[i+1:]...)
			i--
		}
		if words[i] == "(cap)" {
			words[i-1] = strings.ToUpper(words[i-1][:1]) + strings.ToLower(words[i-1][1:])
			words = append(words[:i], words[i+1:]...)
			i--
		}
		if words[i] == "(up," {
			n := words[i+1]
			n = strings.Trim(n, ")")

			input, _ := strconv.Atoi(n)

			for j := i - input; j < i; j++ {
				words[j] = strings.ToUpper(words[j])
			}
			words = append(words[:i], words[i+2:]...)
			i--
		}
		if words[i] == "(low," {
			n := words[i+1]
			n = strings.Trim(n, ")")

			input, _ := strconv.Atoi(n)

			for j := i - input; j < i; j++ {
				words[j] = strings.ToLower(words[j])
			}
			words = append(words[:i], words[i+2:]...)
			i--
		}
		if words[i] == "(cap," {
			n := words[i+1]
			n = strings.Trim(n, ")")

			input, _ := strconv.Atoi(n)

			for j := i - input; j < i; j++ {
				words[j] = strings.ToUpper(words[j][:1]) + strings.ToLower(words[j][1:])
			}
			words = append(words[:i], words[i+2:]...)
			i--
		}
	}
	return strings.Join(words, " ")
}
