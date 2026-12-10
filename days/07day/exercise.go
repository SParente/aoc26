package main

import (
	"aoc26/util"
	"fmt"
)

func main() {
	data := util.Read("./days/07day/input.txt")
	// data := util.Read("./days/07day/demo.txt")

	part1(data)
	fmt.Printf("\n--------------------------------\n\n")
	part2(data)
}

func part1(data []string) {
	matrix := map[string]Point{}
	for _, s := range data {
		err := ParseToPoint(s, matrix)
		if err != nil {
			fmt.Println("Error adding to matrix", err)
		}
	}
	point := matrix["SHOVEL"]

	x, y, err := point.getCoordenates(matrix)
	if err != nil {
		fmt.Println("Error Getting coords", err)
	} else {
		fmt.Printf("SHOVEL IN %d,%d\n", x, y)
	}

}

func part2(data []string) {
	matrix := map[string]Point{}
	for _, s := range data {
		err := ParseToPoint(s, matrix)
		if err != nil {
			fmt.Println("Error adding to matrix", err)
		}
	}
	point := matrix["DWPWBJ"]

	x, y, err := point.getCoordenates(matrix)
	if err != nil {
		fmt.Println("Error Getting coords", err)
	} else {
		fmt.Printf("DWPWBJ IN %d,%d\n", x, y)
	}
}
