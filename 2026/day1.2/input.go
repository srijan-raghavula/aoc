package main

import (
	"os"
)

func getInput(path string) []byte {
	return getRawBytes(path)
}

func getRawBytes(path string) []byte {
	bytes, err := os.ReadFile(path)
	checkErr(err)
	return bytes
}
