package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

func profileJSON(path string) (int, []ColumnReport, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, nil, err
	}

	var rows []map[string]any //slice of map of strings of any data type
	if err := json.Unmarshal(data, &rows); err != nil {
		return 0, nil, fmt.Errorf("expected JSON array of objects: %w", err)
	}

	statsMap := make(map[string]*colStats)
	for _, row := range rows {
		for k := range row {
			if _, exists := statsMap[k]; !exists {
				statsMap[k] = &colStats{name: k, seen: make(map[string]bool)}
			}
		}
	}

	for _, row := range rows {
		for k, s := range statsMap {
			val, exists := row[k]
			if !exists || val == nil {
				s.observe("")
			} else {
				s.observe(fmt.Sprintf("%v", val))
			}
		}
	}

	keys := make([]string, 0, len(statsMap))
	for k := range statsMap {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	reports := make([]ColumnReport, len(keys))
	for i, k := range keys {
		reports[i] = statsMap[k].toReport(len(rows))
	}
	return len(rows), reports, nil
}
