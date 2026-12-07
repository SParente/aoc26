package main

import (
	"fmt"
	"strings"
)

type Microwave struct {
	keys []MicrowaveKey
}

func NewMicrowave(val string) *Microwave {
	keys := []MicrowaveKey{}

	split := strings.SplitSeq(val, " ")

	for v := range split {
		keys = append(keys, GenerateMicrowaveKey(v))
	}

	return &Microwave{
		keys: keys,
	}
}

func (m *Microwave) GetScoreByKeyIdx(idx []int) int {
	score := 0
	for _, v := range idx {
		fmt.Printf("keys: %s. Value: %d\n", m.keys, v)
		score = m.keys[v].press(score)
	}
	return score
}
