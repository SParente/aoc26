package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
)

type Point interface {
	getCoordenates(matrix map[string]Point) (int, int, error)
}

func ParseToPoint(point string, matrix map[string]Point) error {
	absulutePointRegex := regexp.MustCompile(`(\w+) is at (\d+),(\d+)`)
	relativePointRegex := regexp.MustCompile(`(\w+) is ([+-]\d+),([+-]\d+) from (\w+)`)
	betweenPointRegex := regexp.MustCompile(`(\w+) is between (\w+) and (\w+)`)

	match := absulutePointRegex.FindStringSubmatch(point)
	if len(match) != 0 {
		v, err := strconv.ParseInt(match[2], 10, 0)
		if err != nil {
			return err
		}
		x := v
		v, err = strconv.ParseInt(match[3], 10, 0)
		if err != nil {
			return err
		}
		matrix[match[1]] = &AbsulutePoint{
			me: match[1],
			x:  int(x),
			y:  int(v),
		}
		return nil
	}
	match = relativePointRegex.FindStringSubmatch(point)
	if len(match) != 0 {
		v, err := strconv.ParseInt(match[2], 10, 0)
		if err != nil {
			return err
		}
		x := v
		v, err = strconv.ParseInt(match[3], 10, 0)
		if err != nil {
			return err
		}
		matrix[match[1]] = &RelativePoint{
			me:     match[1],
			x:      int(x),
			y:      int(v),
			anchor: match[4],
			myX:    -1,
			myY:    -1,
		}
		return nil
	}
	match = betweenPointRegex.FindStringSubmatch(point)
	if len(match) != 0 {
		matrix[match[1]] = &BetweenPoint{
			me:  match[1],
			a:   match[2],
			b:   match[3],
			myX: -1,
			myY: -1,
		}
		return nil
	}
	return errors.New("Failing Regex")
}

type AbsulutePoint struct {
	me string
	x  int
	y  int
}

func (a *AbsulutePoint) getCoordenates(matrix map[string]Point) (int, int, error) {
	fmt.Println("Searching absulute ", a.me, a.x, a.y)
	return a.x, a.y, nil
}

type RelativePoint struct {
	me     string
	anchor string
	x      int
	y      int
	myX    int
	myY    int
}

func (r *RelativePoint) getCoordenates(matrix map[string]Point) (int, int, error) {
	fmt.Println("Searching relative")
	if r.myX >= 0 && r.myY >= 0 {
		return r.myX, r.myY, nil
	}
	point := matrix[r.anchor]
	if point == nil {
		fmt.Println("Can not find point %s\n", r.anchor)
		return 0, 0, errors.New("not found")
	}
	fmt.Println("Searching anchor: ", r.anchor)
	x, y, err := point.getCoordenates(matrix)
	if err != nil {
		fmt.Println("Can not find point %s\n", r.anchor)
		return 0, 0, errors.New("not found")
	}
	r.myX = x + r.x
	r.myY = y + r.y
	fmt.Println("result of relative of", r.me, r.myX, r.myY)
	return r.myX, r.myY, nil
}

type BetweenPoint struct {
	me  string
	a   string
	b   string
	myX int
	myY int
}

func (b *BetweenPoint) getCoordenates(matrix map[string]Point) (int, int, error) {
	fmt.Println("Searching a Between Point")
	if b.myX >= 0 && b.myY >= 0 {
		return b.myX, b.myY, nil
	}
	pointA := matrix[b.a]
	if pointA == nil {
		fmt.Println("Can not find point %s\n", b.a)
		os.Exit(1)
		return 0, 0, nil
	}
	fmt.Println("Searching left side: ", b.a)
	x1, y1, err1 := pointA.getCoordenates(matrix)
	if err1 != nil {
		fmt.Println("Can not find point %s\n", b.a)
		return 0, 0, err1
	}
	pointB := matrix[b.b]
	if pointB == nil {
		fmt.Println("Can not find point %s\n", b.b)
		return 0, 0, errors.New("not found")
	}
	fmt.Println("Searching right side: ", b.b)
	x2, y2, err2 := pointB.getCoordenates(matrix)
	if err2 != nil {
		fmt.Println("Can not find point %s\n", b.b)
		return 0, 0, err2
	}
	b.myX = x1 + ((x2 - x1) / 2)
	b.myY = y1 + ((y2 - y1) / 2)
	fmt.Println("result of between of", b.me, b.myX, b.myY)
	return b.myX, b.myY, nil
}
