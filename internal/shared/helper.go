package shared

import (
	"os"
	"strings"
)

func ReadInput(inputFileName string) []string {
	data, err := os.ReadFile(inputFileName)
	if err != nil {
		panic(err)
	}

	lines := strings.Split(
		strings.TrimSpace(string(data)),
		"\n",
	)

	return lines
}
