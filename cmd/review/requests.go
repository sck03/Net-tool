package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func requestBodyLimit(method string) int64 {
	switch method {
	case "CreatePlan":
		// 262144 VLAN entries, 512 interfaces, 4094 VLAN definitions and 4096
		// routes fit with JSON escaping/metadata headroom. Domain validation
		// still enforces decoded resource budgets; no device limit is relaxed.
		return 8 << 20
	case "ReviewConfigs":
		// 16 configurations of 512 KiB, including worst-case JSON escaping.
		return 50 << 20
	default:
		return 1 << 20
	}
}

func decodeArguments(w http.ResponseWriter, req *http.Request, method string) ([]json.RawMessage, error) {
	decoder := json.NewDecoder(http.MaxBytesReader(w, req.Body, requestBodyLimit(method)))
	var args []json.RawMessage
	if err := decoder.Decode(&args); err != nil {
		return nil, err
	}
	// Consume the bounded body so extra JSON or oversized trailing whitespace
	// cannot bypass the transport budget.
	if err := decoder.Decode(new(any)); err != io.EOF {
		if err == nil {
			err = fmt.Errorf("expected one argument array")
		}
		return nil, err
	}
	return args, nil
}
