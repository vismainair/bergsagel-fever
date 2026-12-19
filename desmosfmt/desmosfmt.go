package desmosfmt

import (
	"encoding/json"
	"io"
	"strconv"
)

func Write(w io.Writer, curves []string) error {
	expressions := make([]map[string]any, len(curves))
	for i, c := range curves {
		expressions[i] = map[string]any{
			"type":             "expression",
			"id":               strconv.Itoa(i + 1),
			"latex":            c,
			"color":            "#000000",
			"parametricDomain": map[string]string{"min": "0", "max": "1"},
		}
	}
	return json.NewEncoder(w).Encode(expressions)
}
