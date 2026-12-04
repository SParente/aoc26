package main

import "fmt"

type Matrix struct {
	matrix map[int][]int
}

func new_matrix(data []string) *Matrix {
	return &Matrix{
		matrix: create_matrix(data),
	}
}

func create_matrix(data []string) map[int][]int {
	result := make(map[int][]int)

	for row := range len(data) {
		line := data[row]
		for col := range len(line) {
			value := line[col : col+1]
			if value == "#" {
				result[row] = append(result[row], col)
			}
		}
	}

	return result
}

func (m *Matrix) GetRowLen() int {
	return len(m.matrix)
}

func (m *Matrix) GetFirstEntryFromLine(line int) int {
	row := m.matrix[line]
	if len(row) == 0 {
		return -1
	}
	return row[0]
}

func (m *Matrix) GetNextEntryFromLine(line int, curr_col int) int {
	row := m.matrix[line]
	idx := m.getPosition(line, curr_col)

	if idx == len(row)-1 {
		return -1
	}

	return row[idx+1]

}

func (m *Matrix) IsPositionSetted(line int, curr int) bool {
	return m.getPosition(line, curr) >= 0
}

func (m *Matrix) testSquareFromTwoPoints(anchorX int, anchorY int, boatX int, boatY int) bool {
	return m.testSquare(anchorX, anchorY, boatX-anchorX, boatY-anchorY)
}

func (m *Matrix) testSquare(anchorX int, anchorY int, w int, h int) bool {
	fmt.Printf("W=%d\tH=%d\n", w, h)
	if !m.IsPositionSetted(anchorY, anchorX) {
		fmt.Printf("no tree on (%d, %d)\n", anchorX, anchorY)
		return false
	}
	if !m.IsPositionSetted(anchorY+h, anchorX+w) {
		fmt.Printf("no tree on (%d, %d)\n", anchorX+w, anchorY+h)
		return false
	}
	if !m.IsPositionSetted(anchorY+w, anchorX-h) {
		fmt.Printf("no tree on (%d, %d)\n", anchorX-h, anchorY+w)
		return false
	}
	if !m.IsPositionSetted(anchorY+w+h, anchorX+w-h) {
		fmt.Printf("no tree on (%d, %d)\n", anchorX+w-h, anchorY+w+h)
		return false
	}
	return true
}

func (m *Matrix) getEntriesOfRowOverThreeshold(row int, threshold int) []int {
	idx := m.getIndexOfEntryOverThreeshold(row, threshold)
	if idx < 0 {
		return []int{}
	}
	return m.matrix[row][idx:]
}

func (m *Matrix) getIndexOfEntryOverThreeshold(row int, threshold int) int {
	line := m.matrix[row]
	if len(line) == 0 {
		return -1
	}

	for i := range len(line) {
		if line[i] > threshold {
			return i
		}
	}
	return -1
}

func (m *Matrix) getPosition(line int, curr int) int {
	row := m.matrix[line]

	if len(row) == 0 {
		return -1
	}

	for i := range len(row) {
		if row[i] == curr {
			return i
		}
		if row[i] > curr {
			break
		}
	}
	return -1
}
