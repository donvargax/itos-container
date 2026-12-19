package features

import (
	"encoding/json"
	"strings"
)

func anchorsWithoutVolume(resources map[string]string, name string) map[string]string {
	result := make(map[string]string, len(resources))
	for path, value := range resources {
		if path != "/volumes" {
			result[path] = value
			continue
		}
		var kept []string
		for _, line := range strings.Split(value, "\n") {
			var v map[string]any
			_ = json.Unmarshal([]byte(line), &v)
			if v["Name"] != name {
				kept = append(kept, line)
			}
		}
		result[path] = strings.Join(kept, "\n")
	}
	return result
}
