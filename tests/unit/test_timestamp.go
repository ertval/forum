package unit

import (
	"fmt"
	"testing"
	"time"
)

func TestTimestampFormat(t *testing.T) {
	// Current format with nanoseconds
	withNanos := time.Now().Format(time.RFC3339Nano)

	// New format without nanoseconds
	withoutNanos := time.Now().Format("2006-01-02T15:04:05Z07:00")

	fmt.Println("With nanoseconds (old):", withNanos)
	fmt.Println("Without nanoseconds (new):", withoutNanos)
}
