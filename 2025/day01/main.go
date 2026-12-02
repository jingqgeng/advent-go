package main

import (
	"advent-go/internal/shared"
	"fmt"
	"strconv"
)


func partOne(lines []string) {
	acc := 50
	res := 0
	for _, line := range lines {
		direction := line[0]
		dial, err := strconv.Atoi(line[1:])

		if err != nil {
			fmt.Println("Cannot parse dial: %w", err)
			continue
		}
		if direction == 'L' {
			acc -= dial
		} else {
			acc += dial
		}
		if acc%100 == 0 {
			res++
		}
		// fmt.Printf("direction: %c, dial: %d, acc: %d \n", direction, dial, acc)

	}
	fmt.Println(res)

}


func partTwo(lines []string) {
	read := 50
	res := 0
	for _, line := range lines {
		direction := line[0]
		dial, err := strconv.Atoi(line[1:])
		
		if err != nil {
			fmt.Println("Cannot parse dial: %w", err)
			continue
		}
		clicks := int (dial / 100)
		res += clicks
		rem := int (dial % 100)
		acc := 0
		if direction == 'L' {
			acc = read - rem
		} else {
			acc = read + rem
		}
		
		if read % 100 == 0 || (read > 0 && acc <0) || acc > 100 { // pointing at 0 or different signs
			res++
		}

		// get the actual read on dial 
		if acc < 0 {
			read = acc + 100
		} else if acc >= 100 {
			read = acc % 100
		} else {
			read = acc
		}
		
		//fmt.Printf("direction: %c, dial: %d, read: %d, res: %d, clicks: %d, acc: %d \n", direction, dial, read, res, clicks, acc)
	
	}

	fmt.Println(res)
}

func main() {
	lines := shared.ReadInput("input.txt")
	
	partOne(lines)
	partTwo(lines)

}
	