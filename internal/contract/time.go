package contract

import "time"

const timeLayout = "2006-01-02T15:04:05.000Z"

func FormatTime(t time.Time) string { return t.UTC().Format(timeLayout) }
func ParseTime(s string) (time.Time, error) {
	t, err := time.Parse(timeLayout, s)
	if err == nil && FormatTime(t) != s {
		return time.Time{}, &time.ParseError{Layout: timeLayout, Value: s, Message: ": expected canonical UTC milliseconds"}
	}
	return t, err
}
func UnixMS(t time.Time) int64 { return t.UnixMilli() }
