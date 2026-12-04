package main

import (
	"aoc26/util"
	"fmt"
)

func main() {
	data := util.Read("./days/03day/input.txt")
	// data := util.Read("./days/03day/demo.txt")

	matrix := new_matrix(data)

	part1(matrix)
	fmt.Printf("\n--------------------------------\n\n")
	part2(matrix)
}

func part1(matrix *Matrix) {
	counter := 0
	for row := range matrix.GetRowLen() {
		fmt.Printf("Working on line: %d => Counter: %d\n", row, counter)
		anchor := matrix.GetFirstEntryFromLine(row)
		for anchor >= 0 {
			next := matrix.GetNextEntryFromLine(row, anchor)
			for next > 0 {
				size := next - anchor
				if matrix.IsPositionSetted(row+size, anchor) && matrix.IsPositionSetted(row+size, next) {
					counter += 1
				}
				next = matrix.GetNextEntryFromLine(row, next)
			}
			anchor = matrix.GetNextEntryFromLine(row, anchor)
		}
	}
	fmt.Printf("Number of boxes: %d\n", counter)

}

func part2(matrix *Matrix) {
	counter := 0
	for row := range matrix.GetRowLen() {
		fmt.Printf("Working on line: %d => Counter: %d\n", row, counter)
		anchor := matrix.GetFirstEntryFromLine(row)
		for anchor >= 0 {
			for boatRow := row; boatRow < matrix.GetRowLen(); boatRow++ {
				boatRowEntries := matrix.getEntriesOfRowOverThreeshold(boatRow, anchor)
				for _, boatCol := range boatRowEntries {
					if matrix.testSquareFromTwoPoints(anchor, row, boatCol, boatRow) {
						fmt.Printf("Combination with square: Anchor(%d,%d) and Boat(%d,%d)\n", anchor, row, boatCol, boatRow)
						counter++
					} else {
						fmt.Printf("Combination with no square: Anchor(%d,%d) and Boat(%d,%d)\n", anchor, row, boatCol, boatRow)
					}
				}

			}
			anchor = matrix.GetNextEntryFromLine(row, anchor)
		}
	}
	fmt.Printf("Number of boxes: %d\n", counter)
}
