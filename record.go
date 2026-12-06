package ledger

import (
	"time"
)

type Record struct {
	Time time.Time
	// Type
	Level *Severity
	// Category
	Source  string
	Message string
	// ExtensionFields
}
