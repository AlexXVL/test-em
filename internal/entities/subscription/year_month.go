package subscription

import (
	"database/sql/driver"
	"fmt"
	"strings"
	"time"
)

type YearMonth struct {
	time.Time
}

func (ym YearMonth) MarshalJSON() ([]byte, error) {
	if ym.Time.IsZero() {
		return []byte(`null`), nil
	}

	return []byte(`"` + ym.Format("2006-01") + `"`), nil
}

func (ym *YearMonth) UnmarshalJSON(data []byte) error {
	str := strings.Trim(string(data), `"`)

	if str == "null" {
		ym.Time = time.Time{}
		return nil
	}

	parsedTime, err := time.Parse("2006-01", str)
	if err != nil {
		return fmt.Errorf("invalid year-month format '%s': %w", str, err)
	}

	ym.Time = parsedTime
	return nil
}

func (ym YearMonth) Value() (driver.Value, error) {
	if ym.Time.IsZero() {
		return nil, nil
	}

	firstDay := time.Date(ym.Year(), ym.Month(), 1, 0, 0, 0, 0, ym.Location())

	return firstDay, nil
}

func (ym *YearMonth) Scan(value interface{}) error {
	switch v := value.(type) {
	case time.Time:
		ym.Time = v
		return nil
	case nil:
		ym.Time = time.Time{}
		return nil
	default:
		return fmt.Errorf("cannot scan %T into YearMonth", value)
	}
}
