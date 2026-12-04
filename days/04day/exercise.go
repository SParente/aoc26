package main

import (
	"aoc26/util"
	"fmt"
	"strings"
)

func main() {
	data := util.Read("./days/04day/input.txt")
	// data := util.Read("./days/04day/demo.txt")
	// data := util.Read("./days/04day/demo2.txt")

	part1(data)
	fmt.Println("-------------------------")
	part1([]string{strings.Join(data, "")})

}

func part1(data []string) {
	counter := 0
	for _, line := range data {
		windows := []string{}
		for i := range len(line) {
			arr := []string{}
			for _, window := range windows {
				b := line[i]
				window_idx := i % len(window)
				flag := window[window_idx]
				if b == '?' && flag == '?' {
					arr = append(arr, window)
					continue
				}
				if flag == '?' || b == '?' {
					char := strings.ReplaceAll(string([]byte{flag, b}), "?", "")[0]
					ba := []byte(window)
					ba[window_idx] = char
					window = string(ba)
					arr = append(arr, window)
					continue
				}

				if flag == b {
					arr = append(arr, window)
					continue
				}
			}
			windows = arr
			windows = append(windows, line[:i+1])
		}
		min_line := len(windows[0])
		fmt.Printf("line %s => %d\t", line, min_line)
		fmt.Printf("window: %s\n", windows[0])
		counter += min_line
	}

	fmt.Printf("counter is %d\n", counter)
}
