package timeutil

import (
	"fmt"
	"time"
)

func FormatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%ds", int(d.Seconds()))
	}
	minutes := int(d / time.Minute)
	seconds := int((d % time.Minute) / time.Second)
	if seconds > 0 {
		return fmt.Sprintf("%dm%ds", minutes, seconds)
	}
	return fmt.Sprintf("%dm", minutes)
}

func GetLocalTimeNow(timezone string) time.Time {
	loc, _ := time.LoadLocation(timezone)
	return time.Now().In(loc)
}

func GetLocalTimeNowString(timezone string, dateFormat string) string {
	currentTime := GetLocalTimeNow(timezone)
	shortDate := currentTime.Format(dateFormat)
	return shortDate
}

func TruncateToDate(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}
