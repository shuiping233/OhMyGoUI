package text

import (
	"fmt"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/egoist/mygo/ui"
)

// Time 显示相对时间，并在 tooltip 中显示带时区的完整时间。
func Time(c *ui.Context, at time.Time) ui.Element {
	if at.IsZero() {
		return ui.Text(c, "")
	}
	element := ui.Text(c, HumanizeTime(at))
	element.Tooltip(FormatDateTimeZone(at))
	return element
}

// TimeMuted 是时间文本的次要色版本。
func TimeMuted(c *ui.Context, at time.Time) ui.Element {
	element := Time(c, at)
	element.TextColor(c.Theme().TextMuted)
	return element
}

// HumanizeTime 返回相对于当前时间的可读文本。
func HumanizeTime(at time.Time) string {
	return humanize.Time(at)
}

// FormatDateTimeZone 返回本地时区下带偏移和时区名的完整时间。
func FormatDateTimeZone(at time.Time) string {
	return FormatDateTimeZoneIn(at, time.Local)
}

// FormatDateTimeZoneIn 返回指定时区下带偏移和时区名的完整时间。
func FormatDateTimeZoneIn(at time.Time, loc *time.Location) string {
	if loc == nil {
		loc = time.Local
	}
	at = at.In(loc)
	value := at.Format("2006-01-02 15:04:05") + " " + formatUTCOffset(at)
	if zone := zoneLabel(at); zone != "" {
		value += " (" + zone + ")"
	}
	return value
}

func formatUTCOffset(at time.Time) string {
	_, offset := at.Zone()
	if offset == 0 {
		return "UTC"
	}
	sign := "+"
	if offset < 0 {
		sign = "-"
		offset = -offset
	}
	hours := offset / 3600
	minutes := (offset % 3600) / 60
	if minutes == 0 {
		return fmt.Sprintf("GMT%s%d", sign, hours)
	}
	return fmt.Sprintf("GMT%s%d:%02d", sign, hours, minutes)
}

func zoneLabel(at time.Time) string {
	if loc := at.Location().String(); loc != "" && loc != "Local" && loc != "UTC" {
		return loc
	}
	name, _ := at.Zone()
	if name == "" || name == "UTC" {
		return ""
	}
	return name
}
