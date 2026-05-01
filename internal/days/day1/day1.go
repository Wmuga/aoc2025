package day1

import (
	"io"
	"strconv"

	"github.com/wmuga/aoc2024/pkg/utils"
	"github.com/wmuga/aoc2025/pkg/models"
)

const (
	maxNum = 100
)

type Day struct{}

func (Day) Solve1(input []string, debug bool) string {
	print := utils.LazyDebugPrint(debug)

	acc := 50
	zeros := 0
	for n := range parse(input) {
		if n.Error != nil {
			panic(n.Error)
		}

		acc = (acc + n.Res) % maxNum
		if acc < 0 {
			acc += maxNum
		}

		if acc == 0 {
			zeros++
		}

		print("Add %d. Acc: %d. Zeros: %d", func() []interface{} {
			return []any{n.Res, acc, zeros}
		})
	}

	return strconv.Itoa(zeros)
}

func (Day) Solve2(input []string, debug bool) string {
	print := utils.LazyDebugPrint(debug)

	acc := 50
	zeros := 0
	for n := range parse(input) {
		if n.Error != nil {
			panic(n.Error)
		}

		if n.Res >= maxNum {
			zeros += n.Res / maxNum
			n.Res = n.Res % maxNum
		}

		if n.Res <= -maxNum {
			zeros += -n.Res / maxNum
			n.Res %= maxNum
		}

		acc = acc + n.Res

		if acc < 0 {
			if acc != n.Res {
				zeros++
			}
			acc += maxNum
		}

		if acc == 0 {
			zeros++
		}

		if acc >= maxNum {
			zeros++
			acc %= maxNum
		}

		print("Add %d. Acc: %d. Zeros: %d", func() []interface{} {
			return []any{n.Res, acc, zeros}
		})
	}

	return strconv.Itoa(zeros)
}

func parse(input []string) <-chan models.Data[int] {
	return models.ParseChan(input, func(s string) (int, error) {
		if s == "" {
			return 0, io.EOF
		}

		in, err := strconv.Atoi(s[1:])
		if s[0] == 'L' {
			in = -in
		}
		return in, err
	})
}
