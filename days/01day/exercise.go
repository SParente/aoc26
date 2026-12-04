package main

import (
	"aoc26/util"
	"fmt"
	"os"
	"strconv"
)

func main() {
	data := util.Read("./days/01day/input.txt")

	list := NewOrderedList()

	for i := range data {
		key, err := strconv.Atoi(data[i])
		if err != nil {
			fmt.Printf("Error converting string to data: %s with error:\n%s\n", data[i], err)
			os.Exit(1)
		}

		list.add(key)
	}

	first := list.values[:3]
	first_total := 1

	last := list.values[len(list.values)-3:]
	last_total := 1

	for i := range first {
		fmt.Printf("first entry: %d\n", first[i].value)
		first_total *= first[i].value
	}

	for i := range last {
		fmt.Printf("last entry: %d\n", last[i].value)
		last_total *= last[i].value
	}

	fmt.Printf("First Result: %d\n", first_total)
	fmt.Printf("Last Result: %d\n", last_total)
}
