package model

import "strings"

type Attachment struct {
	ID            string `json:"id"`
	ObservationID string `json:"observation_id"`
	Name          string `json:"name"`
	MediaType     string `json:"media_type"`
	Size          int64  `json:"size"`
	Checksum      string `json:"checksum"`
}

func (a Attachment) Valid() bool {
	return a.ID != "" && a.ObservationID != "" && strings.TrimSpace(a.Name) != "" && a.Size >= 0
}
func (a Attachment) IsImage() bool            { return strings.HasPrefix(a.MediaType, "image/") }
func (a Attachment) IsLarge(limit int64) bool { return a.Size > limit }
func (a Attachment) Extension() string {
	index := strings.LastIndex(a.Name, ".")
	if index < 0 {
		return ""
	}
	return strings.ToLower(a.Name[index+1:])
}
func (a Attachment) Descriptor() string                   { return a.Name + " (" + a.MediaType + ")" }
func (a Attachment) WithChecksum(value string) Attachment { a.Checksum = value; return a }
func (a Attachment) SameFile(other Attachment) bool {
	return a.Checksum != "" && a.Checksum == other.Checksum
}
func (a Attachment) Empty() bool { return a.Size == 0 && a.Checksum == "" }
