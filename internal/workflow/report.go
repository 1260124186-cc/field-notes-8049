package workflow

import (
	"example.com/field-notes/internal/model"
	"sort"
)

type Report struct {
	Locations []string
	Tags      []string
	Count     int
}

func BuildReport(items []model.Observation) Report {
	locations := make(map[string]bool)
	tags := make(map[string]bool)
	for _, item := range items {
		locations[item.Location] = true
		for _, tag := range item.Tags {
			tags[tag] = true
		}
	}
	locationList := make([]string, 0, len(locations))
	for value := range locations {
		locationList = append(locationList, value)
	}
	tagList := make([]string, 0, len(tags))
	for value := range tags {
		tagList = append(tagList, value)
	}
	sort.Strings(locationList)
	sort.Strings(tagList)
	return Report{Locations: locationList, Tags: tagList, Count: len(items)}
}
func (r Report) HasLocation(value string) bool {
	for _, item := range r.Locations {
		if item == value {
			return true
		}
	}
	return false
}
func (r Report) HasTag(value string) bool {
	for _, item := range r.Tags {
		if item == value {
			return true
		}
	}
	return false
}
func (r Report) Empty() bool        { return r.Count == 0 }
func (r Report) LocationCount() int { return len(r.Locations) }
func (r Report) TagCount() int      { return len(r.Tags) }
