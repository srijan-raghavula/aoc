package main

import (
	"strings"
)

func parseContent(bytes []byte) []string {
	choppedStr := chopString(string(bytes))
	return choppedStr
}

// Problem specific helpers

func chopString(str string) []string {
	return strings.Split(str, "\n")
}
