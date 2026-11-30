package model

import "fmt"

// JSON haelt rohe jsonb-Inhalte und gibt sie unveraendert wieder aus
// (im Gegensatz zu []byte, das base64-kodiert werden wuerde).
type JSON []byte

func (j JSON) MarshalJSON() ([]byte, error) {
	if len(j) == 0 {
		return []byte("null"), nil
	}
	return j, nil
}

func (j *JSON) Scan(src any) error {
	switch value := src.(type) {
	case nil:
		*j = nil
	case []byte:
		*j = append((*j)[:0], value...)
	case string:
		*j = append((*j)[:0], value...)
	default:
		return fmt.Errorf("unerwarteter json-typ %T", src)
	}
	return nil
}
