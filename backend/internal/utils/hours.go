package utils

import (
	"strconv"
	"strings"
	"time"
)

// Working hours format: "HH:MM-HH:MM"
func IsOpenNow(workingHours string, now time.Time) bool {
	parts := strings.Split(workingHours, "-")
	if len(parts) != 2 {
		return false
	}
	start, ok1 := parseHM(parts[0])
	end, ok2 := parseHM(parts[1])
	if !ok1 || !ok2 {
		return false
	}

	yr, mon, day := now.Date()
	loc := now.Location()
	startT := time.Date(yr, mon, day, start.hour, start.min, 0, 0, loc)
	endT := time.Date(yr, mon, day, end.hour, end.min, 0, 0, loc)
	
	if endT.Before(startT) {
		return !now.Before(startT) || now.Before(endT.Add(24*time.Hour).AddDate(0, 0, -1))
	}
	return (now.Equal(startT) || now.After(startT)) && now.Before(endT)
}

type hm struct{ hour, min int }

func parseHM(s string) (hm, bool) {
	s = strings.TrimSpace(s)
	ps := strings.Split(s, ":")
	if len(ps) != 2 {
		return hm{}, false
	}
	h, err1 := strconv.Atoi(ps[0])
	m, err2 := strconv.Atoi(ps[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return hm{}, false
	}
	return hm{hour: h, min: m}, true
}
