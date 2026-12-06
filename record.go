package ledger

import (
	"fmt"
	"time"
)

type RecordData struct {
	Time     time.Time
	Type     RecordType
	Level    *Severity
	Category Category
	Source   string
	Message  string
	// ExtensionFields
}

type Category string

type RecordType int

const (
	Operational RecordType = iota
	Application
)

func (recordType RecordType) IsValid() bool {
	return recordType >= Operational && recordType <= Application
}

func (recordType RecordType) String() string {
	switch recordType {
	case Operational:
		return "OPERATIONAL"
	case Application:
		return "APPLICATION"
	}

	return ""
}

/*
Record writes a timestamped log at a specified severity level.
Messages below the minimum severity are ignored and no error is returned.
It returns ErrInvalidSeverity if the severity is invalid, ErrShortWrite if the
writer writes fewer bytes than requested, or the writer's error if writing fails.
*/
func (ledger *Ledger) Record(data RecordData) error {
	if !data.Level.IsValid() {
		return ErrInvalidSeverity
	}

	if *data.Level < ledger.minimumSeverity {
		return nil
	}

	severityString := data.Level.String()
	if severityString == "" {
		return errUnknownSeverity
	}
	timestamp := data.Time.Format(time.RFC3339)
	line := fmt.Sprintf("[%s] | [%s] | %s\n", timestamp, severityString, data.Message)

	bytesWritten, err := ledger.writer.Write([]byte(line))
	if err != nil {
		return err
	}
	if bytesWritten != len(line) {
		return ErrShortWrite
	}

	return nil
}
