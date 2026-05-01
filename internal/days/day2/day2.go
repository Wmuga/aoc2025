package day2

import (
	"strconv"

	"github.com/wmuga/aoc2024/pkg/utils"
)

type Day struct{}

var nums = []int64{}

func init() {
	num := int64(10)
	for range 11 {
		nums = append(nums, num)
		num *= 10
	}
}

func (Day) Solve1(input []string, debug bool) string {
	return solve(input, debug, isSilly1)
}

func (Day) Solve2(input []string, debug bool) string {
	return solve(input, debug, isSilly2)
}

func solve(input []string, debug bool, isSilly func(int64) bool) string {
	print := utils.LazyDebugPrint(debug)

	in := parse(input)
	acc := int64(0)

	for i := 0; i < len(in); i += 2 {
		print("range %d-%d", func() []any {
			return []any{in[i], -in[i+1]}
		})

		for num := in[i]; num <= -in[i+1]; num++ {
			if isSilly(num) {
				acc += num
				print("num %d silly. acc: %d", func() []any {
					return []any{num, acc}
				})
			}
		}
	}

	return strconv.FormatInt(acc, 10)
}

func parse(input []string) []int64 {
	res, err := utils.GetInts(input[0])
	if err != nil {
		panic(err)
	}

	return res
}

func isSilly1(num int64) bool {
	l := numLen(num)

	if l%2 == 1 {
		return false
	}

	scale := nums[l/2-1]

	return num/scale == num%scale
}

func isSilly2(num int64) bool {
	l := numLen(num)

outer:
	for scLen := 1; scLen <= l/2; scLen++ {
		if l%scLen != 0 {
			continue
		}

		scale := nums[scLen-1]

		mod := num % scale
		acc := num / scale

		for acc != 0 {
			if acc%scale != mod {
				continue outer
			}

			acc /= scale
		}

		return true
	}

	return false
}

func numLen(num int64) int {
	for i, mx := range nums {
		if num < mx {
			return i + 1
		}
	}
	return len(nums)
}
