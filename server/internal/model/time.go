package model

import (
	"database/sql/driver"
	"fmt"
	"time"
)

// Timestamp marshalt wie `JSON.stringify(new Date())` in der bisherigen
// Next.js-API: UTC, Millisekunden, "Z"-Suffix. Damit bleibt der Response
// byte-kompatibel zum Frontend.
type Timestamp struct {
	time.Time
}

func TS(t time.Time) Timestamp { return Timestamp{Time: t.UTC()} }

func (t Timestamp) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte("null"), nil
	}
	return []byte(`"` + t.Time.UTC().Format("2006-01-02T15:04:05.000Z") + `"`), nil
}

func (t *Timestamp) Scan(src any) error {
	value, err := toTime(src)
	if err != nil {
		return err
	}
	t.Time = value
	return nil
}

// NullTimestamp bildet ein nullable DateTime ab (JSON `null`).
type NullTimestamp struct {
	Time  time.Time
	Valid bool
}

func (t *NullTimestamp) Scan(src any) error {
	if src == nil {
		t.Valid = false
		return nil
	}
	value, err := toTime(src)
	if err != nil {
		return err
	}
	t.Time, t.Valid = value, true
	return nil
}

func (t NullTimestamp) MarshalJSON() ([]byte, error) {
	if !t.Valid {
		return []byte("null"), nil
	}
	return []byte(`"` + t.Time.UTC().Format("2006-01-02T15:04:05.000Z") + `"`), nil
}

func (t NullTimestamp) Value() (driver.Value, error) {
	if !t.Valid {
		return nil, nil
	}
	return t.Time, nil
}

func toTime(src any) (time.Time, error) {
	switch value := src.(type) {
	case time.Time:
		return value.UTC(), nil
	case string:
		parsed, err := time.Parse(time.RFC3339Nano, value)
		if err != nil {
			return time.Time{}, fmt.Errorf("zeitstempel %q: %w", value, err)
		}
		return parsed.UTC(), nil
	case []byte:
		parsed, err := time.Parse(time.RFC3339Nano, string(value))
		if err != nil {
			return time.Time{}, fmt.Errorf("zeitstempel %q: %w", value, err)
		}
		return parsed.UTC(), nil
	default:
		return time.Time{}, fmt.Errorf("unerwarteter zeitstempel-typ %T", src)
	}
}
