package bublyk

import (
	"errors"
	"fmt"
	"time"

	faststrconv "github.com/kaatinga/strconv"
)

// ErrIncorrectFormat is matched, using errors.Is, by every error that Parse returns: the input does not have
// the YYYY-MM-DD format, is not a real calendar date, or is outside the supported range.
var ErrIncorrectFormat = errors.New("incorrect date format")

// Declared once so that rejecting a date does not allocate.
var (
	errYearNotNumber  = fmt.Errorf("%w: year: %w", ErrIncorrectFormat, faststrconv.ErrNotUint16)
	errMonthNotNumber = fmt.Errorf("%w: month: %w", ErrIncorrectFormat, faststrconv.ErrNotByte)
	errDayNotNumber   = fmt.Errorf("%w: day: %w", ErrIncorrectFormat, faststrconv.ErrNotByte)

	errYearOutOfRange  = fmt.Errorf("%w: year must be between 2000 and 2127", ErrIncorrectFormat)
	errMonthOutOfRange = fmt.Errorf("%w: month must be between 1 and 12", ErrIncorrectFormat)
	errDayOutOfRange   = fmt.Errorf("%w: no such day in the month", ErrIncorrectFormat)
)

const (
	monthMask = 0b0000000111100000
	dayMask   = 0b0000000000011111

	maximumDate Date = 0b1111111110011111 // 2127-12-31
	minimumDate Date = 0b0000000000100001 // 2000-01-01

	postgreSQLFormat = "2006-01-02"
)

func Now() Date {
	return NewDateFromTime(time.Now())
}

func CurrentMonth() Date {
	now := Now()
	return NewDate(now.Year(), now.Month(), 1)
}

// Date represents a calendar date starting 2000 year and finishing the year 2127.
//
// The zero value is not a date but means "no date", like NULL in a database: IsSet returns false, String, Format and
// DMYWithDots return "null", Time returns the zero time.Time, and the navigation methods return the zero value again.
// It compares as earlier than any real date. NewDate, NewDateFromTime and Now never return it.
//
// Navigation never leaves the supported range: a step that would go past 2000-01-01 or 2127-12-31 returns that
// boundary date. A loop with the condition date <= end therefore never finishes if end is 2127-12-31; leave it
// explicitly once date == end.
type Date uint16

func (thisDate Date) Year() uint16 {
	return uint16(thisDate>>9) + 2000
}

func (thisDate Date) Month() byte {
	return byte((thisDate & monthMask) >> 5)
}

func (thisDate Date) Day() byte {
	return byte(thisDate & dayMask)
}

func (thisDate Date) IsSet() bool {
	return thisDate != 0
}

func (thisDate Date) IsFuture() bool {
	return thisDate > Now()
}

// MonthAfter reports whether the date falls in a later calendar month than the target date.
// Days are ignored: 2021-06-01 is MonthAfter 2021-05-31.
func (thisDate Date) MonthAfter(date Date) bool {
	if thisDate.Year() == date.Year() {
		return thisDate.Month() > date.Month()
	}
	return thisDate.Year() > date.Year()
}

// MonthBefore reports whether the date falls in an earlier calendar month than the target date.
// Days are ignored: 2021-05-31 is MonthBefore 2021-06-01.
func (thisDate Date) MonthBefore(date Date) bool {
	if thisDate.Year() == date.Year() {
		return thisDate.Month() < date.Month()
	}
	return thisDate.Year() < date.Year()
}

// String returns date as string in the default PostgreSQL date format, YYYY-MM-DD.
func (thisDate Date) String() string {
	if !thisDate.IsSet() {
		return "null"
	}
	return format[string](thisDate)
}

// format prepares a binary or text of the date in PostgreSQL format.
func format[V []byte | string](thisDate Date) V {
	month, day, year := getDateAsBinaries(thisDate)
	var output = make([]byte, 10)
	output[0] = year[0]
	output[1] = year[1]
	output[2] = year[2]
	output[3] = year[3]
	output[4] = '-'

	switch len(month) {
	case 2:
		output[5] = month[0]
		output[6] = month[1]
	default:
		output[5] = '0'
		output[6] = month[0]
	}
	output[7] = '-'

	switch len(day) {
	case 2:
		output[8] = day[0]
		output[9] = day[1]
	default:
		output[8] = '0'
		output[9] = day[0]
	}
	return V(output)
}

func getDateAsBinaries(thisDate Date) ([]byte, []byte, []byte) {
	var month = faststrconv.Byte2Bytes(thisDate.Month())
	var day = faststrconv.Byte2Bytes(thisDate.Day())
	var year = faststrconv.Uint162Bytes(thisDate.Year())
	return month, day, year
}

// DMYWithDots returns date as string in the DD.MM.YYYY format.
func (thisDate Date) DMYWithDots() string {
	if !thisDate.IsSet() {
		return "null"
	}
	month, day, year := getDateAsBinaries(thisDate)
	var output = make([]byte, 10)

	switch len(day) {
	case 2:
		output[0] = day[0]
		output[1] = day[1]
	default:
		output[0] = '0'
		output[1] = day[0]
	}
	output[2] = '.'

	switch len(month) {
	case 2:
		output[3] = month[0]
		output[4] = month[1]
	default:
		output[3] = '0'
		output[4] = month[0]
	}
	output[5] = '.'

	output[6] = year[0]
	output[7] = year[1]
	output[8] = year[2]
	output[9] = year[3]

	return string(output)
}

func (thisDate Date) Format(layout string) string {
	if !thisDate.IsSet() {
		return "null"
	}
	switch layout {
	case postgreSQLFormat:
		return thisDate.String()
	default:
		return makeTime(thisDate.Year(), thisDate.Month(), thisDate.Day()).Format(layout)
	}
}

// Parse converts a string in the YYYY-MM-DD format to a Date.
//
// Unlike NewDate, Parse neither normalizes nor clamps: a date that does not exist, such as 2024-02-30, or that is
// outside the range from 2000-01-01 to 2127-12-31 is an error. Every returned error matches ErrIncorrectFormat.
func Parse(formattedDate string) (Date, error) {
	if len(formattedDate) != len(postgreSQLFormat) {
		return 0, ErrIncorrectFormat
	}
	if formattedDate[4] != '-' || formattedDate[7] != '-' {
		return 0, ErrIncorrectFormat
	}

	year, err := faststrconv.GetUint16(formattedDate[0:4])
	if err != nil {
		return 0, errYearNotNumber
	}

	var month byte
	month, err = faststrconv.GetByte(formattedDate[5:7])
	if err != nil {
		return 0, errMonthNotNumber
	}

	var day byte
	day, err = faststrconv.GetByte(formattedDate[8:10])
	if err != nil {
		return 0, errDayNotNumber
	}

	if year < 2000 || year > 2127 {
		return 0, errYearOutOfRange
	}
	if month == 0 || month > 12 {
		return 0, errMonthOutOfRange
	}
	if day == 0 || day > daysInMonth(year, month) {
		return 0, errDayOutOfRange
	}

	return composeDate(year, month, day), nil
}

// daysInMonth returns the number of days in the month, which must be between 1 and 12.
func daysInMonth(year uint16, month byte) byte {
	switch month {
	case 2:
		if year%4 == 0 && (year%100 != 0 || year%400 == 0) {
			return 29
		}
		return 28
	case 4, 6, 9, 11:
		return 30
	default:
		return 31
	}
}

// Time returns the date as midnight UTC. For the zero Date it returns the zero time.Time, so that IsZero is true.
func (thisDate Date) Time() time.Time {
	if !thisDate.IsSet() {
		return time.Time{}
	}
	return makeTime(thisDate.Year(), thisDate.Month(), thisDate.Day())
}

// NextDay returns the following day, but not later than 2127-12-31. The zero Date stays zero.
// Because 2127-12-31 returns itself, a loop up to that date needs an explicit exit.
func (thisDate Date) NextDay() Date {
	if !thisDate.IsSet() {
		return thisDate
	}
	if thisDate.Day() > 27 {
		return NewDateFromTime(thisDate.Time().AddDate(0, 0, 1))
	}
	return thisDate&^dayMask | (thisDate&dayMask + 1)
}

// PreviousDay returns the preceding day, but not earlier than 2000-01-01. The zero Date stays zero.
func (thisDate Date) PreviousDay() Date {
	if !thisDate.IsSet() {
		return thisDate
	}
	if thisDate.Day() == 1 {
		return NewDateFromTime(thisDate.Time().AddDate(0, 0, -1))
	}
	return thisDate&^dayMask | (thisDate&dayMask - 1)
}

// NextWeek returns the date seven days later, but not later than 2127-12-31. The zero Date stays zero.
func (thisDate Date) NextWeek() Date {
	if !thisDate.IsSet() {
		return thisDate
	}
	if thisDate.Day() > 21 {
		return NewDateFromTime(thisDate.Time().AddDate(0, 0, 7))
	}
	return thisDate&^dayMask | (thisDate&dayMask + 7)
}

// PreviousWeek returns the date seven days earlier, but not earlier than 2000-01-01. The zero Date stays zero.
func (thisDate Date) PreviousWeek() Date {
	if !thisDate.IsSet() {
		return thisDate
	}
	if thisDate.Day() < 8 {
		return NewDateFromTime(thisDate.Time().AddDate(0, 0, -7))
	}
	return thisDate&^dayMask | (thisDate&dayMask - 7)
}

func NewDate(year uint16, month, day byte) Date {
	if year < 2000 {
		return minimumDate
	}
	if year > 2127 {
		return maximumDate
	}
	if day > 28 || month > 12 || day == 0 || month == 0 {
		yearInt, monthMonth, dayInt := makeTime(year, month, day).Date()
		// Normalization may move the date across a year boundary, back outside the supported range.
		if yearInt < 2000 {
			return minimumDate
		}
		if yearInt > 2127 {
			return maximumDate
		}
		year, month, day = uint16(yearInt), byte(monthMonth), byte(dayInt) // #nosec G115 -- yearInt is within 2000-2127 here
	}
	return composeDate(year, month, day)
}

func makeTime(year uint16, month, day byte) time.Time {
	return time.Date(int(year), time.Month(month), int(day), 0, 0, 0, 0, time.UTC)
}

// NewDateFromTime returns the UTC calendar date of the moment t, whatever location t has: 2024-01-01 05:00 at UTC+14
// gives 2023-12-31. To keep the date shown in the location of t, use NewDate with the result of t.Date.
//
// Moments outside the supported range, including the zero time.Time, are clamped to its boundaries.
func NewDateFromTime(t time.Time) Date {
	year, month, day := t.UTC().Date()
	if year < 2000 {
		return minimumDate
	}
	if year > 2127 {
		return maximumDate
	}
	return composeDate(uint16(year), byte(month), byte(day)) // #nosec G115 -- year is within 2000-2127 here
}

func composeDate(year uint16, month, day byte) Date {
	return (Date(year-2000) << 9) + (Date(month) << 5) + Date(day)
}
