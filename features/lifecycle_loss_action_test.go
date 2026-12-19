package features

import (
	"encoding/json"
)

func lossRecord(data sessionRecord) map[string]any {
	var record map[string]any
	_ = json.Unmarshal([]byte(data.Bytes), &record)
	return record
}
