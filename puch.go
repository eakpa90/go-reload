package main

import (
	"regexp"
)

func Punc(s string) string {
	w := regexp.MustCompile(`\s {2}`).ReplaceAllString(s, " ")
	w = regexp.MustCompile(`\s+([,.?;:!])`).ReplaceAllString(w, `$1`)
	w = regexp.MustCompile(`([,.?;:!])([a-zA-Z0-9])`).ReplaceAllString(w, `$1 $2`)

	// fixquote
	w = regexp.MustCompile(`'\s+([^']*?)\s+'`).ReplaceAllString(w, `'$1'`)
	w = regexp.MustCompile(`"\s+([^"]*?)\s+"`).ReplaceAllString(w, `"$1"`)
	return w

}
