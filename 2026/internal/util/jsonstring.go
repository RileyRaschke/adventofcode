package util

import (
	"encoding/json"
)

func JsonString(d any) string {
	b, _ := json.MarshalIndent(d, "", "  ")
	return string(b)
}
