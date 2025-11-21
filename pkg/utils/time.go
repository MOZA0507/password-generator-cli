package utils

import (
	"fmt"
	"time"
)

func DaysAgo(t time.Time) string {
	diff := time.Since(t)
	days := int(diff.Hours() / 24)

	if days == 0 {
		return "today"
	}

	if days == 1 {
		return "1 day ago"
	}

	return fmt.Sprintf("%d days ago", days)
}
