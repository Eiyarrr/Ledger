package ledger

import (
	"fmt"
	"time"
)

type RecordData struct {
	Time     time.Time
	Type     RecordType
	Severity Severity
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
	if !data.Severity.IsValid() {
		return ErrInvalidSeverity
	}

	if data.Severity < ledger.minimumSeverity {
		return nil
	}

	if !data.Type.IsValid() {
		return ErrInvalidType
	}

	timestamp := data.Time.Format(time.RFC3339)

	recordType := data.Type.String()

	severityString := data.Severity.String()
	if severityString == "" {
		return errUnknownSeverity
	}

	record := fmt.Sprintf(`
	@RECORD\n
	\tTIME: %v\n
	\tTYPE: %s\n
	\tCATEGORY: %s\n
	\tSEVERITY: %s\n
	\tSOURCE: %s\n
	\tMESSAGE: %q\n
	@END`,
	timestamp, recordType, data.Category, severityString, data.Source, data.Message)

	bytesWritten, err := ledger.writer.Write([]byte(record))
	if err != nil {
		return err
	}
	if bytesWritten != len(record) {
		return ErrShortWrite
	}

	return nil
}
