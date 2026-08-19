package model

import "strings"

type Observer struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
	Team        string `json:"team"`
	Active      bool   `json:"active"`
}

func (o Observer) Valid() bool { return o.ID != "" && strings.TrimSpace(o.DisplayName) != "" }
func (o Observer) Label() string {
	if o.Team == "" {
		return o.DisplayName
	}
	return o.DisplayName + " / " + o.Team
}
func (o Observer) CanSubmit() bool                { return o.Active && o.Valid() }
func (o Observer) WithTeam(value string) Observer { o.Team = strings.TrimSpace(value); return o }
func (o Observer) Deactivate() Observer           { o.Active = false; return o }
func (o Observer) Activate() Observer             { o.Active = true; return o }
func (o Observer) Matches(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	return strings.Contains(strings.ToLower(o.ID), value) || strings.Contains(strings.ToLower(o.DisplayName), value)
}
func ValidObserverSearch(value string) bool { return strings.TrimSpace(value) != "" }
func (o Observer) Initials() string {
	parts := strings.Fields(o.DisplayName)
	if len(parts) == 0 {
		return ""
	}
	if len(parts) == 1 {
		return strings.ToUpper(parts[0][:1])
	}
	return strings.ToUpper(parts[0][:1] + parts[len(parts)-1][:1])
}
