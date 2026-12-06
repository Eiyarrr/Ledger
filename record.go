package ledger

import (
	"time"
)

type Record struct {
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
