package service

import (
	"example.com/field-notes/internal/model"
	"example.com/field-notes/internal/repository"
	"testing"
)

func TestAttachmentIDsRemainDecimalAfterNineUploads(t *testing.T) {
	svc := NewAttachmentService(repository.NewAttachmentStore())
	for index := 1; index <= 10; index++ {
		item, err := svc.Add("obs-1", "sample.txt", "text/plain", int64(index))
		if err != nil {
			t.Fatalf("upload %d: %v", index, err)
		}
		want := "att-00" + string(rune('0'+index))
		if index == 10 {
			want = "att-010"
		}
		if item.ID != want {
			t.Fatalf("upload %d id=%q want %q", index, item.ID, want)
		}
	}
}

var _ = model.Attachment{}
