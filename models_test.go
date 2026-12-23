package bublyk

import (
	"errors"
	"fmt"
	"testing"
	"time"

	faststrconv "github.com/kaatinga/strconv"
)

func TestNewDate(t *testing.T) {
	cases := []struct {
		year, month, day int
		want             string
	}{
		{2021, 2, 28, "2021-02-28"},
		{2001, 2, 28, "2001-02-28"},
		{2021, 12, 31, "2021-12-31"},
		{2021, 1, 1, "2021-01-01"},
		{2000, 1, 1, "2000-01-01"},
		{2127, 12, 31, "2127-12-31"},
		{2031, 1, 1, "2031-01-01"},
	}
	for _, tt := range cases {
		t.Run(fmt.Sprintf("%04d-%02d-%02d", tt.year, tt.month, tt.day), func(t *testing.T) {
			newTime := time.Date(tt.year, time.Month(tt.month), tt.day, 0, 0, 0, 0, time.UTC)
			date := NewDateFromTime(newTime)
			if uint16(tt.year) != date.Year() {
				t.Errorf("Year is incorrect.\nhave %v\nwant %v", date.Year(), tt.year)
			}

			if byte(tt.month) != date.Month() {
				t.Log("error NewDateFromTime", date.Month())
				t.Errorf("Month is incorrect.\nhave %v\nwant %v", date.Month(), tt.month)
			}

			if byte(tt.day) != date.Day() {
				t.Errorf("Day is incorrect.\nhave %v\nwant %v", date.Day(), tt.day)
			}

			date2 := NewDate(uint16(tt.year), byte(tt.month), byte(tt.day))
			if uint16(tt.year) != date2.Year() {
				t.Errorf("Year is incorrect.\nhave %v\nwant %v", date.Year(), tt.year)
			}

			if byte(tt.month) != date2.Month() {
				t.Logf("error NewDate")
				t.Errorf("Month is incorrect.\nhave %v\nwant %v", date.Month(), tt.month)
			}

			if byte(tt.day) != date2.Day() {
				t.Errorf("Day is incorrect.\nhave %v\nwant %v", date.Day(), tt.day)
			}

			if tt.want != date.String() {
				t.Errorf("String() = %v, want %v", date.String(), tt.want)
			}

			t.Logf("%16b\n", date)
			t.Log(date.String())
		})
	}

	// Test for the maximum date.
	d := NewDate(2227, 12, 31)
	if maximumDate != d {
		t.Errorf("maximumDate = %v, want %v", d, maximumDate)
	}

	// Test for the minimum date.
	d = NewDate(1999, 1, 1)
	if minimumDate != d {
		t.Errorf("minimumDate = %v, want %v", d, minimumDate)
	}
}

func TestDate_Format(t *testing.T) {
	cases := []struct {
		this   Date
		layout string
		want   string
	}{
		{maximumDate, postgreSQLFormat, "2127-12-31"},
		{maximumDate, time.RFC822, "31 Dec 27 00:00 UTC"},
		{Date(0), postgreSQLFormat, "null"},
		{Date(0), time.RFC822, "null"},
	}
	for _, tt := range cases {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.this.Format(tt.layout); got != tt.want {
				t.Errorf("Format() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDate_NextDay(t *testing.T) {
	cases := []struct {
		name string
		this Date
		want Date
	}{
		{"Regular day end of month", NewDate(2021, 12, 31), NewDate(2022, 1, 1)},
		{"Regular day middle of month", NewDate(2021, 12, 1), NewDate(2021, 12, 2)},
		{"End of February non-leap year", NewDate(2021, 2, 28), NewDate(2021, 3, 1)},
		{"End of February leap year", NewDate(2024, 2, 29), NewDate(2024, 3, 1)},
		{"End of 30-day month", NewDate(2021, 4, 30), NewDate(2021, 5, 1)},
		{"End of 31-day month", NewDate(2021, 7, 31), NewDate(2021, 8, 1)},
		{"Maximum date boundary", NewDate(2127, 12, 31), maximumDate},
		{"Already at maximum", maximumDate, maximumDate},
		{"Minimum date", minimumDate, NewDate(2000, 1, 2)},
		{"Near minimum date", NewDate(2000, 1, 2), NewDate(2000, 1, 3)},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.this.NextDay(); got != tt.want {
				t.Errorf("NextDay() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDate_PreviousDay(t *testing.T) {
	var cases = []struct {
		name string
		this Date
		want Date
	}{
		{"Regular day end of month", NewDate(2021, 12, 31), NewDate(2021, 12, 30)},
		{"Regular day middle of month", NewDate(2021, 12, 2), NewDate(2021, 12, 1)},
		{"First day to previous month - Feb", NewDate(2021, 3, 1), NewDate(2021, 2, 28)},
		{"First day to leap day", NewDate(2024, 3, 1), NewDate(2024, 2, 29)}, // Leap year
		{"Regular consecutive days", NewDate(2021, 3, 2), NewDate(2021, 3, 1)},
		{"Year boundary", NewDate(2022, 1, 1), NewDate(2021, 12, 31)},       // Year boundary
		{"Already at minimum", minimumDate, minimumDate},                    // Already at minimum
		{"One day after minimum", NewDate(2000, 1, 2), NewDate(2000, 1, 1)}, // Near minimum
		{"Below minimum date", NewDate(1999, 1, 1), minimumDate},            // Below minimum
		{"First day of April", NewDate(2023, 4, 1), NewDate(2023, 3, 31)},   // Month with 31 days
		{"First day of month after 30-day month", NewDate(2023, 6, 1), NewDate(2023, 5, 31)},
		{"First day of March in leap year", NewDate(2020, 3, 1), NewDate(2020, 2, 29)},
		{"First day of March in regular year", NewDate(2023, 3, 1), NewDate(2023, 2, 28)},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.this.PreviousDay(); got != tt.want {
				t.Errorf("PreviousDay() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDate_NextWeek(t *testing.T) {
	cases := []struct {
		name       string
		this, want Date
	}{
		{"End of year boundary", NewDate(2021, 12, 31), NewDate(2022, 1, 7)},
		{"Start of month", NewDate(2021, 12, 1), NewDate(2021, 12, 8)},
		{"End of February non-leap year", NewDate(2021, 2, 28), NewDate(2021, 3, 7)},
		{"Start of February", NewDate(2021, 2, 1), NewDate(2021, 2, 8)},
		{"Leap day", NewDate(2024, 2, 29), NewDate(2024, 3, 7)},
		{"Near maximum date", NewDate(2127, 12, 25), NewDate(2128, 1, 1)},
		{"Last day of maximum year", NewDate(2127, 12, 31), maximumDate},
		{"Already at maximum date", maximumDate, maximumDate},
		{"Minimum date", minimumDate, NewDate(2000, 1, 8)},
		{"Near minimum date", NewDate(2000, 1, 2), NewDate(2000, 1, 9)},
		{"Month with 31 days", NewDate(2023, 5, 31), NewDate(2023, 6, 7)},
		{"Month with 30 days", NewDate(2023, 4, 30), NewDate(2023, 5, 7)},
		{"Mid-month regular case", NewDate(2023, 7, 15), NewDate(2023, 7, 22)},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.this.NextWeek(); got != tt.want {
				t.Errorf("NextWeek() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDate_PreviousWeek(t *testing.T) {
	tests := []struct {
		name       string
		this, want Date
	}{
		{"Standard case - end of month", NewDate(2021, 12, 31), NewDate(2021, 12, 24)},
		{"Year boundary - early January", NewDate(2022, 1, 3), NewDate(2021, 12, 27)},
		{"Month boundary - start of month", NewDate(2021, 12, 1), NewDate(2021, 11, 24)},
		{"February to previous month", NewDate(2021, 3, 2), NewDate(2021, 2, 23)},
		{"Within same month", NewDate(2021, 3, 9), NewDate(2021, 3, 2)},
		{"Leap year February", NewDate(2024, 3, 5), NewDate(2024, 2, 27)},
		{"Near minimum date", NewDate(2000, 1, 8), NewDate(2000, 1, 1)},
		{"Exactly 7 days from minimum", NewDate(2000, 1, 8), NewDate(2000, 1, 1)},
		{"Less than 7 days from minimum", NewDate(2000, 1, 4), NewDate(2000, 1, 1)},
		{"At minimum edge", NewDate(2000, 1, 1), minimumDate},
		{"Already at minimum", minimumDate, minimumDate},
		{"Edge case - before minimum", NewDate(1999, 12, 31), minimumDate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.this.PreviousWeek(); got != tt.want {
				t.Errorf("PreviousWeek() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		formattedDate string
		want          Date
		wantErr       bool
	}{
		{"2021-12-01", NewDate(2021, 12, 1), false},
		{"2000-01-01", minimumDate, false},
		{"2127-12-31", maximumDate, false},
		{"2024-02-29", NewDate(2024, 2, 29), false},
		{"invalid", Date(0), true},
		{"2021-13-01", Date(0), true}, // Month 13
		{"2021-12-32", Date(0), true}, // Day 32
		{"21-12-01", Date(0), true},   // Wrong format
		{"2021/12/01", Date(0), true}, // Wrong separators
		{"", Date(0), true},           // Empty string
		{"2021-1-1", Date(0), true},   // Missing leading zeros
		{"2021-00-15", Date(0), true}, // Month 0
		{"2021-06-00", Date(0), true}, // Day 0
		{"2021-XX-15", Date(0), true}, // Invalid month characters
		{"2021-12-XX", Date(0), true}, // Invalid day characters
		{"XXXX-12-15", Date(0), true}, // Invalid year characters
		{"2127-12-32", Date(0), true}, // Day after the maximum date
		{"2000-01-00", Date(0), true}, // Day before the minimum date
		{"20 4-01-01", Date(0), true}, // Space instead of a digit in the year
		{"202!-0)-0(", Date(0), true}, // Punctuation sharing the low bits with digits
		{"2024-0 -1 ", Date(0), true}, // Spaces instead of digits in month and day
		{"0000-00-00", Date(0), true}, // Zero date of some databases
		{"1999-12-31", Date(0), true}, // Before the supported range
		{"2128-01-01", Date(0), true}, // After the supported range
		{"2200-01-01", Date(0), true}, // After the supported range
		{"2024-02-30", Date(0), true}, // Impossible in any year
		{"2023-02-29", Date(0), true}, // Not a leap year
		{"2100-02-29", Date(0), true}, // Century that is not a leap year
		{"2024-04-31", Date(0), true}, // 30-day month
	}
	for _, tt := range tests {
		t.Run(tt.formattedDate, func(t *testing.T) {
			got, err := Parse(tt.formattedDate)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && !errors.Is(err, ErrIncorrectFormat) {
				t.Errorf("Parse() error = %v does not match ErrIncorrectFormat", err)
			}
			if got != tt.want {
				t.Errorf("Parse() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestParse_KeepsConversionError(t *testing.T) {
	_, err := Parse("abcd-01-01")
	if !errors.Is(err, faststrconv.ErrNotUint16) {
		t.Errorf("Parse() error = %v does not match ErrNotUint16", err)
	}
}

// TestParse_AgainstTimePackage checks every year, month and day combination that fits the format near the range.
func TestParse_AgainstTimePackage(t *testing.T) {
	for year := 1998; year <= 2129; year++ {
		for month := 0; month <= 13; month++ {
			for day := 0; day <= 32; day++ {
				input := fmt.Sprintf("%04d-%02d-%02d", year, month, day)
				_, timeErr := time.Parse(postgreSQLFormat, input)
				valid := timeErr == nil && year >= 2000 && year <= 2127

				got, err := Parse(input)
				if (err == nil) != valid {
					t.Fatalf("Parse(%q) error = %v, want valid = %v", input, err, valid)
				}
				if valid && got.String() != input {
					t.Fatalf("Parse(%q) = %v", input, got)
				}
			}
		}
	}
}

func TestDate_IsFuture(t *testing.T) {
	tests := []struct {
		date Date
		want bool
	}{
		{NewDate(2020, 12, 12), false},
		{NewDate(2035, 12, 12), true},
	}
	for _, tt := range tests {
		t.Run(tt.date.String(), func(t *testing.T) {
			if got := tt.date.IsFuture(); got != tt.want {
				t.Errorf("IsFuture() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_binary(t *testing.T) {
	tests := []struct {
		thisDate Date
		want     string
	}{
		{NewDate(2022, 10, 10), "2022-10-10"},
		{NewDate(2000, 1, 1), "2000-01-01"},
	}
	for _, tt := range tests {
		t.Run(tt.thisDate.String(), func(t *testing.T) {
			receivedDate := format[string](tt.thisDate)
			if receivedDate != tt.want {
				t.Errorf("format() = %v, want %v", receivedDate, tt.want)
			}
		})
	}
}

func TestCurrentMonth(t *testing.T) {
	tests := []struct {
		name string
	}{
		{"now1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CurrentMonth()
			if got.Day() != 1 {
				t.Errorf("CurrentMonth() returned incorrect day = %v", got.Day())
			}
		})
	}
}

func TestDate_DMYWithDots(t *testing.T) {
	tests := []struct {
		thisDate Date
		want     string
	}{
		{NewDate(2000, 1, 1), "01.01.2000"},
		{NewDate(2022, 11, 11), "11.11.2022"},
		{Date(0), "null"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.thisDate.DMYWithDots(); got != tt.want {
				t.Errorf("DMYWithDots() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDate_String(t *testing.T) {
	tests := []struct {
		thisDate Date
		want     string
	}{
		{0, "null"},
		{NewDate(2022, 10, 10), "2022-10-10"},
	}
	for _, tt := range tests {
		t.Run(tt.thisDate.String(), func(t *testing.T) {
			if got := tt.thisDate.String(); got != tt.want {
				t.Errorf("String() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDate_IsSet(t *testing.T) {
	tests := []struct {
		name     string
		thisDate Date
		want     bool
	}{
		{"Zero date", Date(0), false},
		{"Valid date", NewDate(2021, 12, 1), true},
		{"Minimum date", minimumDate, true},
		{"Maximum date", maximumDate, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.thisDate.IsSet(); got != tt.want {
				t.Errorf("IsSet() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDate_MonthAfter(t *testing.T) {
	tests := []struct {
		name     string
		thisDate Date
		target   Date
		want     bool
	}{
		{"Same year, later month", NewDate(2021, 6, 15), NewDate(2021, 3, 10), true},
		{"Same year, earlier month", NewDate(2021, 3, 15), NewDate(2021, 6, 10), false},
		{"Same year, same month", NewDate(2021, 6, 15), NewDate(2021, 6, 10), false},
		{"Later year, earlier month", NewDate(2022, 1, 15), NewDate(2021, 12, 10), true},
		{"Earlier year, later month", NewDate(2021, 12, 15), NewDate(2022, 1, 10), false},
		{"Same date", NewDate(2021, 6, 15), NewDate(2021, 6, 15), false},
		{"One year later", NewDate(2022, 6, 15), NewDate(2021, 6, 15), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.thisDate.MonthAfter(tt.target); got != tt.want {
				t.Errorf("MonthAfter() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDate_MonthBefore(t *testing.T) {
	tests := []struct {
		name     string
		thisDate Date
		target   Date
		want     bool
	}{
		{"Same year, earlier month", NewDate(2021, 3, 15), NewDate(2021, 6, 10), true},
		{"Same year, later month", NewDate(2021, 6, 15), NewDate(2021, 3, 10), false},
		{"Same year, same month", NewDate(2021, 6, 15), NewDate(2021, 6, 10), false},
		{"Earlier year, later month", NewDate(2021, 12, 15), NewDate(2022, 1, 10), true},
		{"Later year, earlier month", NewDate(2022, 1, 15), NewDate(2021, 12, 10), false},
		{"Same date", NewDate(2021, 6, 15), NewDate(2021, 6, 15), false},
		{"One year earlier", NewDate(2021, 6, 15), NewDate(2022, 6, 15), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.thisDate.MonthBefore(tt.target); got != tt.want {
				t.Errorf("MonthBefore() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDate_Time(t *testing.T) {
	tests := []struct {
		name     string
		thisDate Date
	}{
		{"Regular date", NewDate(2021, 6, 15)},
		{"Minimum date", minimumDate},
		{"Maximum date", maximumDate},
		{"Leap day", NewDate(2024, 2, 29)},
		{"End of year", NewDate(2021, 12, 31)},
		{"Start of year", NewDate(2021, 1, 1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.thisDate.Time()
			if got.Year() != int(tt.thisDate.Year()) {
				t.Errorf("Time().Year() = %v, want %v", got.Year(), tt.thisDate.Year())
			}
			if byte(got.Month()) != tt.thisDate.Month() {
				t.Errorf("Time().Month() = %v, want %v", got.Month(), tt.thisDate.Month())
			}
			if got.Day() != int(tt.thisDate.Day()) {
				t.Errorf("Time().Day() = %v, want %v", got.Day(), tt.thisDate.Day())
			}
		})
	}
}

func TestNewDate_InvalidInputs(t *testing.T) {
	tests := []struct {
		name        string
		year        uint16
		month, day  byte
		wantYear    uint16
		wantMonth   byte
		wantDay     byte
		description string
	}{
		{"Zero month", 2021, 0, 15, 2020, 12, 15, "Month 0 should normalize"},
		{"Zero day", 2021, 6, 0, 2021, 5, 31, "Day 0 should normalize"},
		{"Month 13", 2021, 13, 15, 2022, 1, 15, "Month 13 should normalize to next year"},
		{"Day 32 in January", 2021, 1, 32, 2021, 2, 1, "Day 32 should normalize"},
		{"Day 30 in February non-leap", 2021, 2, 30, 2021, 3, 2, "Feb 30 should normalize"},
		{"Day 31 in April", 2021, 4, 31, 2021, 5, 1, "April 31 should normalize"},
		{"Month 13 at maximum year", 2127, 13, 1, 2127, 12, 31, "Normalization past maximum should clamp, not wrap"},
		{"Day 32 at maximum date", 2127, 12, 32, 2127, 12, 31, "Normalization past maximum should clamp, not wrap"},
		{"Day 0 at minimum date", 2000, 1, 0, 2000, 1, 1, "Normalization below minimum should clamp, not wrap"},
		{"Month 0 at minimum year", 2000, 0, 15, 2000, 1, 1, "Normalization below minimum should clamp, not wrap"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := NewDate(tt.year, tt.month, tt.day)
			if got.Year() != tt.wantYear {
				t.Errorf("NewDate(%v, %v, %v).Year() = %v, want %v (%s)",
					tt.year, tt.month, tt.day, got.Year(), tt.wantYear, tt.description)
			}
			if got.Month() != tt.wantMonth {
				t.Errorf("NewDate(%v, %v, %v).Month() = %v, want %v (%s)",
					tt.year, tt.month, tt.day, got.Month(), tt.wantMonth, tt.description)
			}
			if got.Day() != tt.wantDay {
				t.Errorf("NewDate(%v, %v, %v).Day() = %v, want %v (%s)",
					tt.year, tt.month, tt.day, got.Day(), tt.wantDay, tt.description)
			}
		})
	}
}

func TestNow(t *testing.T) {
	now := Now()
	if !now.IsSet() {
		t.Errorf("Now() returned unset date")
	}
	currentTime := time.Now().UTC()
	if now.Year() != uint16(currentTime.Year()) {
		t.Errorf("Now().Year() = %v, want %v", now.Year(), currentTime.Year())
	}
}

func TestDate_ZeroValue(t *testing.T) {
	var zero Date

	steps := []struct {
		name string
		step func(Date) Date
	}{
		{"NextDay", Date.NextDay},
		{"PreviousDay", Date.PreviousDay},
		{"NextWeek", Date.NextWeek},
		{"PreviousWeek", Date.PreviousWeek},
	}
	for _, tt := range steps {
		if got := tt.step(zero); got != zero {
			t.Errorf("%s() of the zero Date = %016b, want zero", tt.name, got)
		}
	}

	if got := zero.Time(); !got.IsZero() {
		t.Errorf("Time() of the zero Date = %v, want the zero time", got)
	}
	if zero.IsFuture() {
		t.Error("the zero Date must not be in the future")
	}
	if zero >= minimumDate {
		t.Error("the zero Date must be earlier than any real date")
	}
}

// TestDate_NavigationWholeRange compares navigation from every supported date with the time package.
func TestDate_NavigationWholeRange(t *testing.T) {
	first, last := minimumDate.Time(), maximumDate.Time()
	expected := func(moment time.Time, days int) string {
		moment = moment.AddDate(0, 0, days)
		if moment.Before(first) {
			moment = first
		}
		if moment.After(last) {
			moment = last
		}
		return moment.Format(postgreSQLFormat)
	}

	for moment := first; !moment.After(last); moment = moment.AddDate(0, 0, 1) {
		date := NewDateFromTime(moment)
		if !date.Time().Equal(moment) {
			t.Fatalf("%v.Time() = %v, want %v", date, date.Time(), moment)
		}
		for days, got := range map[int]Date{
			1:  date.NextDay(),
			-1: date.PreviousDay(),
			7:  date.NextWeek(),
			-7: date.PreviousWeek(),
		} {
			if want := expected(moment, days); got.String() != want {
				t.Fatalf("%v moved by %d days = %v, want %v", date, days, got, want)
			}
		}
	}
}

func TestNewDateFromTime_UsesUTC(t *testing.T) {
	east := time.FixedZone("UTC+14", 14*60*60)
	west := time.FixedZone("UTC-12", -12*60*60)
	tests := []struct {
		name   string
		moment time.Time
		want   Date
	}{
		{"UTC", time.Date(2024, 1, 1, 23, 59, 59, 0, time.UTC), NewDate(2024, 1, 1)},
		{"East, UTC date is the day before", time.Date(2024, 1, 1, 5, 0, 0, 0, east), NewDate(2023, 12, 31)},
		{"East, same UTC date", time.Date(2024, 1, 1, 14, 0, 0, 0, east), NewDate(2024, 1, 1)},
		{"West, UTC date is the day after", time.Date(2024, 2, 28, 12, 0, 0, 0, west), NewDate(2024, 2, 29)},
		{"West, same UTC date", time.Date(2024, 2, 28, 11, 0, 0, 0, west), NewDate(2024, 2, 28)},
		{"UTC year before the range", time.Date(2000, 1, 1, 5, 0, 0, 0, east), minimumDate},
		{"UTC year enters the range", time.Date(1999, 12, 31, 12, 0, 0, 0, west), minimumDate},
		{"UTC year after the range", time.Date(2127, 12, 31, 12, 0, 0, 0, west), maximumDate},
		{"UTC year still in the range", time.Date(2128, 1, 1, 5, 0, 0, 0, east), maximumDate},
		{"Zero time", time.Time{}, minimumDate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NewDateFromTime(tt.moment); got != tt.want {
				t.Errorf("NewDateFromTime(%v) = %v, want %v", tt.moment, got, tt.want)
			}
		})
	}
}
