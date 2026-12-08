package main

import (
	"aoc26/util"
	"fmt"
	"strings"
)

func main() {
	data := util.Read("./days/05day/input.txt")
	// data := util.Read("./days/05day/demo.txt")

	// part1(data)
	fmt.Println("-------------------------")
	part2(data)

}

func part1(data []string) {
	micro := NewMicrowave(data[0])
	num := len(strings.Split(data[0], " "))
	tree := util.NewTree()
	calculate_score_1(micro, tree, []int{}, num)
	tree.Print()
	fmt.Printf("score: %d\n", tree.GetTotal())

}

func part2(data []string) {
	micro := NewMicrowave(data[0])
	num := len(strings.Split(data[0], " "))
	tree := util.NewTree()
	calculate_score_2(micro, tree, []int{}, num)
	tree.Print()
	fmt.Printf("score: %d\n", tree.GetTotal())

}

func calculate_score_1(m *Microwave, tree *util.Tree, base []int, max_len int) {
	for i := range max_len {
		arr := append(base, i)
		v := m.GetScoreByKeyIdx(arr)
		if v != 0 {
			tree.Insert(v)
		}
		if len(arr) < 3 {
			calculate_score_1(m, tree, arr, max_len)
		}
	}
}

func calculate_score_2(m *Microwave, tree *util.Tree, base []int, max_len int) {
	for i := range max_len {
		arr := append(base, i)
		prev := m.GetScoreByKeyIdx(base)
		v := m.GetScoreByKeyIdx(arr)

		fmt.Printf("i: %d\tlen: %d\n", i, len(arr))

		if prev == v {
			continue
		}
		if v >= 10000 {
			continue
		}
		if v != 0 {
			newEntry := tree.Insert(v)
			if !newEntry {
				continue
			}

		}
		calculate_score_2(m, tree, arr, max_len)
	}
}
