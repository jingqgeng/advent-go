package main 

import (
	"advent-go/internal/shared"
	"fmt"
	"strings"
	"strconv"
)


func coungDigits(i int ) int {

	return 0
}

func main () {
	lines := shared.ReadInput("input.txt")
	idRanges := strings.Split(lines[0], "," ,)
	pairs := make([][] int, len(idRanges))
	for i, idRange := range idRanges {
		pair := strings.Split(idRange, "-", )
		start, err := strconv.Atoi(pair[0])
		if err != nil {
			panic(err)
		}
		end, err := strconv.Atoi(pair[1])
		if err != nil {
			panic(err)
		}

		fmt.Printf("start: %d, end: %d\n", start, end)
		pairs[i] = [] int {start, end}
	} 

}
	