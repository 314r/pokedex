package main
import (
	"strings"
)

func cleanInput(text string) [] string {
	var output []string
	output = strings.Fields(strings.TrimSpace(strings.ToLower(text)))
	return output
} 
