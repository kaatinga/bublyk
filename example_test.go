package bublyk_test

import (
	"fmt"

	"github.com/kaatinga/bublyk"
)

// NextDay returns the last supported date, 2127-12-31, again, so the loop needs an explicit exit.
func ExampleDate_NextDay() {
	startDate := bublyk.NewDate(2127, 12, 29)
	endDate := bublyk.NewDate(2127, 12, 31)

	for date := startDate; date <= endDate; date = date.NextDay() {
		fmt.Println(date)

		if date == endDate {
			break
		}
	}

	// Output:
	// 2127-12-29
	// 2127-12-30
	// 2127-12-31
}
