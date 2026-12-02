package main

import (
	"fmt"

	"github.com/yatoenough/aoc2026/internal/day1"
	"github.com/yatoenough/aoc2026/internal/day2"
	"github.com/yatoenough/aoc2026/internal/utils"
)

func main() {
	EvalDay1()
	EvalDay2()
}

func EvalDay1() {
	inputPath := "inputs/day1.txt"

	fmt.Println("--- Day 1 ---")
	fmt.Println("\nPart 1")

	f := utils.GetInputFile(inputPath)
	res := day1.Day1(f, true)
	fmt.Printf("%d\n", res)

	_ = f.Close()

	fmt.Println("\nPart 2")

	f = utils.GetInputFile(inputPath)

	res = day1.Day1(f, false)
	fmt.Printf("%d\n", res)

	_ = f.Close()
}

func EvalDay2() {
	inputPath := "inputs/day2.txt"

	fmt.Println("\n--- Day 2 ---")
	fmt.Println("\nPart 1")

	f := utils.GetInputFile(inputPath)
	res := day2.Day2(f, false)
	fmt.Printf("%d\n", res)

	_ = f.Close()

	fmt.Println("\nPart 2")

	f = utils.GetInputFile(inputPath)

	res = day2.Day2(f, true)
	fmt.Printf("%d\n", res)

	_ = f.Close()
}
