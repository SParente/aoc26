package main

import (
	"aoc26/util"
	"fmt"
)

func main() {
	data := util.Read("./days/03day/input.txt")
	// data := util.Read("./days/03day/demo.txt")

	part1(data)

}

func part1(data []string) {
	counter := 0
	windows := []string{}
	for _, line := range data {
		for i := range len(line) {
			arr := []string{}
			for _, window := range windows {
				if isWindowValid(window, i, line[i]) {
					arr = append(arr, window)
				}
			}
			windows = append(windows, line[:i])
		}
	}

	fmt.Printf("counter is %d\n", counter)
}

func isWindowValid(window string, i int, b byte) bool {

}
