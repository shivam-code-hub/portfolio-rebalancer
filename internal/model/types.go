package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

type AllocationMap map[string]float64

func (a AllocationMap) Value() (driver.Value, error) {
	if a == nil {
		return []byte("{}"), nil
	}
	b, err := json.Marshal(a)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func (a *AllocationMap) Scan(value any) error {
	if value == nil {
		*a = AllocationMap{}
		return nil
	}

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, a)
	case string:
		return json.Unmarshal([]byte(v), a)
	default:
		return fmt.Errorf("unsupported type for AllocationMap scan: %T", value)
	}
}
