package days

import (
	"github.com/wmuga/aoc2024/pkg/models"
	"github.com/wmuga/aoc2024/pkg/picker"

	"github.com/wmuga/aoc2025/internal/days/day1"
	"github.com/wmuga/aoc2025/internal/days/day2"
)

var days = []models.Day{
	day1.Day{},
	day2.Day{},
}

func Populate(d *picker.DayRunner) *picker.DayRunner {
	for i, day := range days {
		d.AddDay(picker.AoCDay{
			DayNum: i + 1,
			Solver: day,
		})
	}

	return d
}
