package compare

import (
	"fmt"
	"time"
)

// getAge calculates the age of a resource
func getAge(creationTime time.Time) string {
	duration := time.Since(creationTime)

	if duration.Hours() >= 24 {
		days := int(duration.Hours() / 24)
		return fmt.Sprintf("%dd", days)
	} else if duration.Hours() >= 1 {
		hours := int(duration.Hours())
		return fmt.Sprintf("%dh", hours)
	} else {
		minutes := int(duration.Minutes())
		return fmt.Sprintf("%dm", minutes)
	}
}
