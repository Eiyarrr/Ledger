/*
Ledger provides a simple logging library.
*/

package ledger

import (
	"fmt"
	"io"
	"time"
)

/*
Ledger manages logging output and the minimum severity to record.
*/
type Ledger struct {
	writer          io.Writer
	minimumSeverity Severity
}

// struct containing information that needs to be recorded
type entry struct {
	timestamp time.Time
	severity  Severity
	message   string
}

/*
New creates a Ledger that writes to writer
with the minimum severity set to Info by default.
It returns ErrNoWriter if the writer is nil.
*/
func New(writer io.Writer) (*Ledger, error) {
	if writer == nil {
		return nil, ErrNoWriter
	}

	ledger := Ledger{
		writer:          writer,
		minimumSeverity: Info,
	}
	return &ledger, nil
}

/*
SetMinimumSeverity sets the minimum severity a Ledger will record.
It returns ErrInvalidSeverity if the severity is invalid and
leaves the existing minimum severity unchanged
*/
func (ledger *Ledger) SetMinimumSeverity(severity Severity) error {
	if severity.IsValid() {
		ledger.minimumSeverity = severity
		return nil
	}
	return ErrInvalidSeverity
}

