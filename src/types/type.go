package types

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

var jst = time.FixedZone("UTC+9", 9*3600)

// My custom JST time type
type JSTTime struct {
	time.Time
}

func NewJSTTime(t time.Time) JSTTime {
	return JSTTime{
		Time: t.In(jst),
	}
}

func (t JSTTime) MarshalJSON() ([]byte, error) {
	if t.Time.IsZero() {
		return []byte("null"), nil
	}

	// Force to JST regardless of what zone it was in before
	return json.Marshal(t.In(jst).Format(time.RFC3339))
}

func (t *JSTTime) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		// deref and set it to the zero value of our custom struct
		*t = JSTTime{}
		return nil
	}

	// Parses whatever zone is provided in the string...
	tt, err := time.Parse(time.RFC3339, strings.Trim(string(b), `"`))
	if err != nil {
		return err
	}

	// ...and immediately converts it to the JST zone for internal use.
	t.Time = tt.In(jst)
	return nil
}

// Used to convert to a format the DB will store our value as
func (t JSTTime) Value() (driver.Value, error) {
	if t.Time.IsZero() {
		return nil, nil
	}

	// The DB driver sends the time value, already located in JST
	// Y-m-d H:i:sP
	// 2025-12-10 15:18:33+09:00
	// fmt.Print("About to try and store this ", t.In(jst).Format("2006-01-02 15:04:05-07:00"), "\n")
	return t.In(jst).Format("2006-01-02 15:04:05-07:00"), nil
}

// Scan() implementation refined to rely on standard DB behavior
func (t *JSTTime) Scan(src any) error {
	if src == nil {
		t.Time = time.Time{}
		return nil
	}

	switch v := src.(type) {
	case time.Time:
		// The standard driver usually gives you a UTC time.Time struct.
		// Your job is to *force* it into the JST location immediately.
		t.Time = v.In(jst)
		return nil
		// You typically don't need the []byte or string cases unless using unusual DB drivers/columns
	default:
		return fmt.Errorf("unsupported Scan type %T", src)
	}
}

// For the Stringer interface so that printf works nicely with my struct
func (t JSTTime) String() string {
	// This is is the null value....
	if t.Time.IsZero() {
		// TODO not sure if this will error or can I just use the below general case
		panic("SHOW ME THIS SHIT. THIS SHOULDN'T HAPPEN")
	}

	return t.In(jst).Format(time.RFC3339)
}
