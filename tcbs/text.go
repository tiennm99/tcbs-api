package tcbs

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Text decodes a JSON string, or a JSON number or boolean as its literal
// text. TCBS sends some fields either way: an order number can arrive as "17"
// or 17, and an order price as "1198.7" or "MTL (1198)".
type Text string

// UnmarshalJSON implements json.Unmarshaler.
func (t *Text) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if len(b) == 0 || bytes.Equal(b, []byte("null")) {
		*t = ""
		return nil
	}
	switch b[0] {
	case '"':
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return fmt.Errorf("tcbs: decode text: %w", err)
		}
		*t = Text(s)
		return nil
	case '{', '[':
		return fmt.Errorf("tcbs: decode text: unexpected %c", b[0])
	}
	*t = Text(b)
	return nil
}

// String returns the value as a string.
func (t Text) String() string {
	return string(t)
}
