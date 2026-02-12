package util

import (
	"strconv"
	"strings"
	"time"
)

// SetOnlyTimeFormat sets the time of the given date to the specified format (HH:MM:SS).
// The format must be a string in the format "HH:MM:SS" where HH is hours (00-23),
// MM is minutes (00-59), and SS is seconds (00-59). If the format is invalid, the function panics.
//
// Parameters:
//   - date: The original date and time.
//   - format: The time format string in "HH:MM:SS".
//
// Returns:
//
//	A new time.Time object with the same date as the input but with the time set to the specified format.
//
// Panics:
//
//	If the format is not in the "HH:MM:SS" format or if any of the time components are out of range.
func SetOnlyTimeFormat(date time.Time, format string) time.Time {

	split := strings.Split(format, ":")
	if len(split) != 3 {
		panic("format must be HH:MM:SS")
	}

	hh, mm, ss := Must(strconv.Atoi(split[0])), Must(strconv.Atoi(split[1])), Must(strconv.Atoi(split[2]))

	if !(0 <= hh && hh <= 23) {
		panic("HH:MM:SS , HH must between 00 - 23")
	}

	if !(0 <= mm && mm <= 59) {
		panic("HH:MM:SS , MM must between 00 - 59")
	}

	if !(0 <= ss && ss <= 59) {
		panic("HH:MM:SS , SS must between 00 - 59")
	}

	return time.Date(date.Year(), date.Month(), date.Day(), hh, hh, ss, 0, date.Location())
}

func BeforeOrEqual(t1, t2 time.Time) bool {
	return t1.Equal(t2) || t1.Before(t2)
}

func AfterOrEqual(t1, t2 time.Time) bool {
	return t1.Equal(t2) || t1.After(t2)
}

func BetweenOrEqual(t, start, end time.Time) bool {
	return AfterOrEqual(t, start) && BeforeOrEqual(t, end)
}

func Between(t, start, end time.Time) bool {
	return t.After(start) && t.Before(end)
}

func IsOverlapping(s1, e1, s2, e2 time.Time) bool {
	return Between(s1, s2, e2) || Between(e1, s2, e2) || Between(s2, s1, e1) || Between(e2, s1, e1)
}
