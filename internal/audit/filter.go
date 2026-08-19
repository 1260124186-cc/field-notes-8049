package audit

import "strings"

func FilterAction(records []Record, action string) []Record {
	out := make([]Record, 0, len(records))
	for _, record := range records {
		if record.Action == action {
			out = append(out, record)
		}
	}
	return out
}
func FilterEntity(records []Record, entity string) []Record {
	out := make([]Record, 0, len(records))
	for _, record := range records {
		if record.Entity == entity {
			out = append(out, record)
		}
	}
	return out
}
func Search(records []Record, text string) []Record {
	text = strings.ToLower(strings.TrimSpace(text))
	if text == "" {
		return append([]Record(nil), records...)
	}
	out := make([]Record, 0)
	for _, record := range records {
		if strings.Contains(strings.ToLower(record.Action), text) || strings.Contains(strings.ToLower(record.Entity), text) {
			out = append(out, record)
		}
	}
	return out
}
func CountActions(records []Record) map[string]int {
	out := make(map[string]int)
	for _, record := range records {
		out[record.Action]++
	}
	return out
}
func Latest(records []Record) (Record, bool) {
	if len(records) == 0 {
		return Record{}, false
	}
	latest := records[0]
	for _, record := range records[1:] {
		if record.At.After(latest.At) {
			latest = record
		}
	}
	return latest, true
}
