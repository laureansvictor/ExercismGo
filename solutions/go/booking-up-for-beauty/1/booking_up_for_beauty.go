package booking

import "time"
import "fmt"

// Schedule returns a time.Time from a string containing a date.
func Schedule(date string) time.Time {
	layout := "1/2/2006 15:04:05"
	t, _ := time.Parse(layout, date)
	fmt.Println(date, t)
	return t
}

// HasPassed returns whether a date has passed.
func HasPassed(date string) bool {
	start := time.Now()
	layout := "January 2, 2006 15:04:05"
	t, _ := time.Parse(layout, date)
	result := start.Compare(t)
	fmt.Println("comparison", result)
	if result >0 {
		return true
	}
	return false
}

// IsAfternoonAppointment returns whether a time is in the afternoon.
func IsAfternoonAppointment(date string) bool {
	layout := "Monday, January 2, 2006 15:04:05"
	t, _ := time.Parse(layout, date)
	if t.Hour() >= 12 && t.Hour() < 18 {
		return true
	}
	return false
}

// Description returns a formatted string of the appointment time.
func Description(date string) string {
	t := Schedule(date)
	result := t.Format("Monday, January 2, 2006, at 15:04.")
	return "You have an appointment on "+ result
	
}

// AnniversaryDate returns a Time with this year's anniversary.
func AnniversaryDate() time.Time {
	t := time.Date(2012, time.September, 15, 00, 00, 0, 0, time.UTC)
	sameDayNow := time.Date(time.Now().Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), 0, t.Location())
	return sameDayNow
}
