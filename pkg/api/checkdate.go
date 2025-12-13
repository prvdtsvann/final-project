package api

import (
	"fmt"
	"time"

	"github.com/prvdtsvaan/final-project/pkg/db"
)

func checkDate(task *db.Task) error {
	now := time.Now()
	today := now.Format(dateFormat)

	if task.Date == "" {
		task.Date = today
	}

	t, err := time.Parse(dateFormat, task.Date)
	if err != nil {
		return fmt.Errorf("incorrect date format: %v", err)
	}

	var next string
	if len(task.Repeat) > 0 {
		next, err = NextDate(now, task.Date, task.Repeat)
		if err != nil {
			return fmt.Errorf("invalid repeat rule: %v", err)
		}
	}

	if task.Date == today {
		return nil
	}

	if !afterNow(t, now) {
		if len(task.Repeat) == 0 {
			task.Date = today
		} else {
			task.Date = next
		}
	}
	return nil
}

func afterNow(date, now time.Time) bool {
	return date.After(now)
}
