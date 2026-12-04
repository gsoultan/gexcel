// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>

package format

import (
	"testing"
	"time"
)

// Serials must hold for every date Excel has, not only for the 292 years
// a time.Duration can span.
func TestSerialFarDates(t *testing.T) {
	for _, c := range []struct {
		y      int
		m      time.Month
		d      int
		serial float64
	}{
		{2026, time.January, 1, 46023},
		{2192, time.December, 31, 107018},
		{2200, time.January, 1, 109575},
		{3000, time.January, 1, 401769},
		{9999, time.December, 31, 2958465},
	} {
		day := time.Date(c.y, c.m, c.d, 0, 0, 0, 0, time.UTC)
		if got := ToSerial(day, false); got != c.serial {
			t.Errorf("ToSerial(%s) = %v, want %v", day.Format("2006-01-02"), got, c.serial)
		}
		if got := FromSerial(c.serial, false); !got.Equal(day) {
			t.Errorf("FromSerial(%v) = %s, want %s", c.serial, got.Format("2006-01-02"), day.Format("2006-01-02"))
		}
		noon := day.Add(12 * time.Hour)
		if got := ToSerial(noon, false); got != c.serial+0.5 {
			t.Errorf("ToSerial(%s noon) = %v, want %v", day.Format("2006-01-02"), got, c.serial+0.5)
		}
	}
	if got := ToSerial(time.Date(2200, time.January, 1, 0, 0, 0, 0, time.UTC), true); got != 109575-1462 {
		t.Errorf("1904 system: %v", got)
	}
}
