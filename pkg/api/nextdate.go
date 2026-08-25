package api

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", err
	}

	if repeat == "" {
		return "", fmt.Errorf("repeat rule is empty")
	}

	parts := strings.Fields(repeat)
	if len(parts) == 0 {
		return "", fmt.Errorf("invalid repeat rule")
	}

	switch parts[0] {
	case "d":
		if len(parts) != 2 {
			return "", fmt.Errorf("invalid day interval")
		}

		interval, err := strconv.Atoi(parts[1])
		if err != nil || interval < 1 || interval > 400 {
			return "", fmt.Errorf("invalid day interval")
		}

		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}

	case "y":
		if len(parts) != 1 {
			return "", fmt.Errorf("invalid yearly rule")
		}

		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}

	case "w":
		if len(parts) != 2 {
			return "", fmt.Errorf("invalid weekly rule")
		}

		weekdays := [8]bool{}
		for _, value := range strings.Split(parts[1], ",") {
			day, err := strconv.Atoi(value)
			if err != nil || day < 1 || day > 7 {
				return "", fmt.Errorf("invalid weekday")
			}
			weekdays[day] = true
		}

		for {
			date = date.AddDate(0, 0, 1)
			weekday := int(date.Weekday())
			if weekday == 0 {
				weekday = 7
			}

			if afterNow(date, now) && weekdays[weekday] {
				break
			}
		}

	case "m":
		if len(parts) < 2 || len(parts) > 3 {
			return "", fmt.Errorf("invalid monthly rule")
		}

		days := [32]bool{}
		negativeDays := [3]bool{}

		for _, value := range strings.Split(parts[1], ",") {
			day, err := strconv.Atoi(value)
			if err != nil || day == 0 || day > 31 || day < -2 {
				return "", fmt.Errorf("invalid day of month")
			}

			if day < 0 {
				negativeDays[-day] = true
			} else {
				days[day] = true
			}
		}

		months := [13]bool{}
		if len(parts) == 3 {
			for _, value := range strings.Split(parts[2], ",") {
				month, err := strconv.Atoi(value)
				if err != nil || month < 1 || month > 12 {
					return "", fmt.Errorf("invalid month")
				}
				months[month] = true
			}
		} else {
			for month := 1; month <= 12; month++ {
				months[month] = true
			}
		}

		if !hasValidMonthlyDate(days, negativeDays, months) {
			return "", fmt.Errorf("invalid monthly rule")
		}

		for {
			date = date.AddDate(0, 0, 1)
			if !afterNow(date, now) || !months[int(date.Month())] {
				continue
			}

			lastDay := time.Date(date.Year(), date.Month()+1, 0, 0, 0, 0, 0, date.Location()).Day()
			validDay := days[date.Day()]

			if negativeDays[1] && date.Day() == lastDay {
				validDay = true
			}
			if negativeDays[2] && date.Day() == lastDay-1 {
				validDay = true
			}

			if validDay {
				break
			}
		}

	default:
		return "", fmt.Errorf("unsupported repeat rule")
	}

	return date.Format(dateFormat), nil
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	if value := r.FormValue("now"); value != "" {
		parsed, err := time.Parse(dateFormat, value)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		now = parsed
	}

	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	result, err := NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(result))
}

func afterNow(date, now time.Time) bool {
	d := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	n := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	return d.After(n)
}

func hasValidMonthlyDate(days [32]bool, negativeDays [3]bool, months [13]bool) bool {
	if negativeDays[1] || negativeDays[2] {
		return true
	}

	for month := 1; month <= 12; month++ {
		if !months[month] {
			continue
		}
		lastDay := time.Date(2024, time.Month(month)+1, 0, 0, 0, 0, 0, time.UTC).Day()
		for day := 1; day <= lastDay; day++ {
			if days[day] {
				return true
			}
		}
	}

	return false
}
