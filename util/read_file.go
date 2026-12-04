package util

import (
	"fmt"
	"os"
	"strings"
)

func Read(path string) []string {
	file, err := os.ReadFile(path)
	if err != nil {
		fmt.Println("Error reading file,", err)
		os.Exit(1)
	}

	var f = ""
	f = string(file)

	result := strings.Split(f, "\n")

	result = result[:len(result)-1]

	return result
}
