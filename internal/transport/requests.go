package transport

import (
	"net/url"
	"strings"
)

type QueueRequest struct {
	Tag      string
	Location string
	Text     string
}

func ParseQueueRequest(values url.Values) QueueRequest {
	return QueueRequest{Tag: strings.TrimSpace(values.Get("tag")), Location: strings.TrimSpace(values.Get("location")), Text: strings.TrimSpace(values.Get("text"))}
}
func (q QueueRequest) Empty() bool { return q.Tag == "" && q.Location == "" && q.Text == "" }
func (q QueueRequest) Values() map[string]string {
	return map[string]string{"tag": q.Tag, "location": q.Location, "text": q.Text}
}
func JoinValues(q QueueRequest) string { return q.Tag + "|" + q.Location + "|" + q.Text }
func SanitizePath(value string) string { return strings.Trim(strings.TrimSpace(value), "/") }
