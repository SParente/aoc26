package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
)

type KeyType int

type MicrowaveKey interface {
	press(int) int
}

var NORMAL_REGEX = regexp.MustCompile(`\[\d+\]`)
var MULTIPLICATION_REGEX = regexp.MustCompile(`\[\*\d+\]`)
var DIVISION_REGEX = regexp.MustCompile(`\[\\\d+\]`)
var BACKSPACE_REGEX = regexp.MustCompile(`\[bksp\]`)
var OCTO_REGEX = regexp.MustCompile(`\[oct\]`)
var REPLACE_REGEX = regexp.MustCompile(`\[\d+->\d+\]`)

func GenerateMicrowaveKey(str string) MicrowaveKey {
	switch {
	case NORMAL_REGEX.MatchString(str):
		match := NORMAL_REGEX.FindStringSubmatch(str)
		val, err := strconv.Atoi(match[0][1 : len(match[0])-1])
		if err != nil {
			fmt.Printf("Error parsing %s\n", match[0])
			os.Exit(1)
		}
		return NormalMicrowaveKey{
			value: val,
		}
	case MULTIPLICATION_REGEX.MatchString(str):
		match := NORMAL_REGEX.FindStringSubmatch(str)
		val, err := strconv.Atoi(match[0][2 : len(match[0])-1])
		if err != nil {
			fmt.Printf("Error parsing %s\n", match[0])
			os.Exit(1)
		}
		return OperatiorMicrowaveKey{
			value:    val,
			operator: '*',
		}
	case DIVISION_REGEX.MatchString(str):
		match := NORMAL_REGEX.FindStringSubmatch(str)
		val, err := strconv.Atoi(match[0][2 : len(match[0])-1])
		if err != nil {
			fmt.Printf("Error parsing %s\n", match[0])
			os.Exit(1)
		}
		return OperatiorMicrowaveKey{
			value:    val,
			operator: '/',
		}
	case BACKSPACE_REGEX.MatchString(str):
		return ActionMicrowaveKey{
			operator: 'b',
		}
	case OCTO_REGEX.MatchString(str):
		return ActionMicrowaveKey{
			operator: 'o',
		}
	case REPLACE_REGEX.MatchString(str):
		match := NORMAL_REGEX.FindStringSubmatch(str)
		val1, err1 := strconv.Atoi(match[0][2 : len(match[0])-1])
		if err1 != nil {
			fmt.Printf("Error parsing %s\n", match[0])
			os.Exit(1)
		}
		val2, err2 := strconv.Atoi(match[1])
		if err2 != nil {
			fmt.Printf("Error parsing %s\n", match[0])
			os.Exit(1)
		}
		return ReplaceMicrowaveKey{
			source: val1,
			target: val2,
		}
	}
	return nil
}

type NormalMicrowaveKey struct {
	value int
}

func (n NormalMicrowaveKey) press(score int) int {
	return score*10 + n.value
}

type OperatiorMicrowaveKey struct {
	value    int
	operator byte
}

func (o OperatiorMicrowaveKey) press(score int) int {
	if o.operator == '*' {
		return score * o.value
	}
	if o.operator == '/' {
		return score / o.value
	}
	return score
}

type ActionMicrowaveKey struct {
	operator byte
}

func (a ActionMicrowaveKey) press(score int) int {
	if a.operator == 'b' {

	}
	if a.operator == 'o' {

	}
	return score
}

type ReplaceMicrowaveKey struct {
	source int
	target int
}

func (r ReplaceMicrowaveKey) press(score int) int {
	return score
}
