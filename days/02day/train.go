package main

import (
	"fmt"
	"os"
)

type TrainStation int

const (
	Red TrainStation = iota
	Orange
	Yellow
	Green
	Blue
	Violet
)

type Train struct {
	current TrainStation
	count   int
}

func NewTrain() *Train {
	return &Train{
		current: Red,
		count:   0,
	}
}

func parseTrainStation(char string) TrainStation {
	switch char {
	case "r":
		return Red
	case "o":
		return Orange
	case "y":
		return Yellow
	case "g":
		return Green
	case "b":
		return Blue
	case "v":
		return Violet
	}
	fmt.Printf("Wrong Train Station: %s\n", char)
	os.Exit(1)
	return Red
}

func parseFromTrainStation(char TrainStation) string {
	switch char {
	case Red:
		return "r"
	case Orange:
		return "o"
	case Yellow:
		return "y"
	case Green:
		return "g"
	case Blue:
		return "b"
	case Violet:
	default:
		return "v"
	}
	return "v"
}

func (t *Train) moveTo(nextTrainStation TrainStation) {
	for true {
		t.move()
		if t.current == nextTrainStation {
			break
		}
	}
}

func (t *Train) move() {
	t.current = t.current.Next()
	t.count += 1
}

func (current TrainStation) Next() TrainStation {
	return (current + 1) % (Violet + 1)
}

func (current TrainStation) Prev() TrainStation {
	value := current - 1
	if value < 0 {
		return Violet
	}
	return value
}
