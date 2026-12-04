package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	numberSlice := []int{}

	bytes, _ := os.ReadFile("day1input.txt")

	currentNums := []string{}

	for _, number := range bytes {
		if string(number) == "\n" {
			fullString := ""
			for _, i := range currentNums {
				fullString += i
			}
			fullInt, err := strconv.Atoi(fullString)
			if err != nil {
				fmt.Println("Atoi failed")
			}
			numberSlice = append(numberSlice, fullInt)
			currentNums = nil
			continue
		}
		currentNums = append(currentNums, string(number))
	}

	numberMap := make(map[int]int)

	for _, num := range numberSlice {
		count, found := numberMap[num]
		if found {
			numberMap[num] = count + 1
		} else {
			numberMap[num] = 1
		}

	}

	type numCounts struct {
		num   int
		count int
	}

	pairs := make([]numCounts, len(numberMap))

	for num, count := range numberMap {
		pairs = append(pairs, numCounts{num, count})
	}

	sort.Slice(pairs, func(a, b int) bool {
		return pairs[a].count < pairs[b].count
	})

	for _, i := range pairs {
		fmt.Printf("num: %v --- count: %v \n", i.num, i.count)
	}
}
