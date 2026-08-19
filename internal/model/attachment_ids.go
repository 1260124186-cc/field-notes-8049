package model

import "fmt"

func AttachmentID(sequence int64) string {
	return fmt.Sprintf("att-%03d", sequence)
}

func ValidAttachmentID(value string) bool {
	if len(value) != 7 || value[:4] != "att-" {
		return false
	}
	for _, digit := range value[4:] {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	return true
}
