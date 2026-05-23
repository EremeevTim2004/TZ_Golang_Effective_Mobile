package model

import "time"

const MonthYearFormat = "01-2006"

func ParseMonthYear(s string) (time.Time, error) {
	return time.Parse(MonthYearFormat, s)
}

func FormatMonthYear(t time.Time) string {
	return t.Format(MonthYearFormat)
}