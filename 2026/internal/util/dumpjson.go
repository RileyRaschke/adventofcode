package util

import (
	"encoding/json"
	"fmt"
)

func DumpJson(d any) {
	b, _ := json.MarshalIndent(d, "", "  ")
	fmt.Printf("%s\n", string(b))
}
