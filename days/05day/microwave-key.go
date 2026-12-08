package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type KeyType int

type MicrowaveKey interface {
	press(int) int
}

var NORMAL_REGEX = regexp.MustCompile(`\[\d+\]`)
var MULTIPLICATION_REGEX = regexp.MustCompile(`\[\*\d+\]`)
var DIVISION_REGEX = regexp.MustCompile(`\[\/\d+\]`)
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
		match := MULTIPLICATION_REGEX.FindStringSubmatch(str)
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
		match := DIVISION_REGEX.FindStringSubmatch(str)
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
		match := REPLACE_REGEX.FindStringSubmatch(str)
		match = strings.Split(match[0], "->")
		fmt.Printf("Split %s\n", match)
		val1, err1 := strconv.Atoi(match[0][1:])
		if err1 != nil {
			fmt.Printf("Error parsing 1%s:%s\n", match[0], err1)
			os.Exit(1)
		}
		val2, err2 := strconv.Atoi(match[1][:len(match[0])-1])
		if err2 != nil {
			fmt.Printf("Error parsing 2%s%s\n", match[1], err2)
			os.Exit(1)
		}
		return ReplaceMicrowaveKey{
			source: val1,
			target: val2,
		}
	}
	fmt.Printf("Error parsing %s\n", str)
	os.Exit(1)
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
		str := strconv.FormatInt(int64(score), 10)
		if len(str) <= 1 {
			return 0
		}
		str = str[:len(str)-1]
		val, err := strconv.ParseInt(str, 10, 0)
		if err != nil {
			os.Exit(1)
		}
		return int(val)
	}
	if a.operator == 'o' {
		str := strconv.FormatInt(int64(score), 8)
		if len(str) <= 1 {
			return 0
		}
		val, err := strconv.ParseInt(str, 10, 0)
		if err != nil {
			os.Exit(1)
		}
		return int(val)
	}
	return score
}

type ReplaceMicrowaveKey struct {
	source int
	target int
}

func (r ReplaceMicrowaveKey) press(score int) int {
	result := 0
	str := strconv.FormatInt(int64(score), 10)
	for i := range str {
		result *= 10
		c := str[i]
		if int(c-'0') == r.source {
			result += r.target
		} else {
			result += int(c - '0')
		}
	}

	return result
}
