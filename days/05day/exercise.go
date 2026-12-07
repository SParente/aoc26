package main

import (
	"aoc26/util"
	"fmt"
)

func main() {
	data := util.Read("./days/05day/input.txt")
	// data := util.Read("./days/05day/demo.txt")

	part1(data)
	fmt.Println("-------------------------")

}

func part1(_ []string) {
	micro := NewMicrowave("[8] [123]")
	score := micro.GetScoreByKeyIdx([]int{1})
	fmt.Printf("score: %d\n", score)

}
