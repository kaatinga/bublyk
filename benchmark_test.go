package bublyk

import (
	"testing"
	"time"
)

func BenchmarkNewString(b *testing.B) {
	b.ReportAllocs()
	date := Now()
	for i := 0; i < b.N; i++ {
		_ = date.String()
	}
}

func BenchmarkWithAssets(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		maximumDate.Format(postgreSQLFormat)
	}
}

func BenchmarkUsingTime(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		maximumDate.Format("2006_01-02")
	}
}

func BenchmarkShiftByTime(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		NewDate(2021, 12, 31).NextDay()
	}
}

func BenchmarkShiftByBitwise(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		NewDate(2021, 12, 25).NextDay()
	}
}

func BenchmarkParse(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = Parse("2024-02-29")
	}
}

func BenchmarkParseInvalid(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = Parse("abcd-01-01")
	}
}

func BenchmarkNewDateFromTime(b *testing.B) {
	b.ReportAllocs()
	moment := time.Date(2024, 1, 1, 5, 0, 0, 0, time.FixedZone("UTC+14", 14*60*60))

	for i := 0; i < b.N; i++ {
		NewDateFromTime(moment)
	}
}

func BenchmarkPreviousDay(b *testing.B) {
	b.ReportAllocs()
	date := NewDate(2021, 12, 25)

	for i := 0; i < b.N; i++ {
		date.PreviousDay()
	}
}

func BenchmarkNextWeek(b *testing.B) {
	b.ReportAllocs()
	date := NewDate(2021, 12, 15)

	for i := 0; i < b.N; i++ {
		date.NextWeek()
	}
}

func BenchmarkTime(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = maximumDate.Time()
	}
}
