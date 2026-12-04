package main

import (
	"aoc26/util"
	"fmt"
)

func main() {
	data := util.Read("./days/02day/input.txt")
	// data := util.Read("./days/02day/demo.txt")
	str := data[0]
	fmt.Printf("input: %s\n", str)

	part1(str)
	part2(str)
}

func part1(str string) {
	moveTrain(str)
}

func part2(str string) {
	groups := map[TrainStation]int{}

	for i := range str {
		station := parseTrainStation(str[i : i+1])
		groups[station] += 1
	}
	reorder := ""

	station := Red

	for true {
		count := groups[station]
		for range count {
			reorder = reorder + parseFromTrainStation(station)
		}
		station = station.Prev()
		if station == Red {
			break
		}
	}

	fmt.Printf("reorder: %s\n", reorder)
	moveTrain(reorder)
}

func moveTrain(str string) {
	train := NewTrain()
	for i := range str {
		next := parseTrainStation(str[i : i+1])
		train.moveTo(next)
	}
	fmt.Printf("total steps: %d\n", train.count)
}
