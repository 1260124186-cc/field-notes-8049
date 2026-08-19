package model

import "time"

type ReviewDecision string

const (
	DecisionApproved  ReviewDecision = "approved"
	DecisionNeedsData ReviewDecision = "needs_data"
)

type Review struct {
	ID            string         `json:"id"`
	ObservationID string         `json:"observation_id"`
	Reviewer      string         `json:"reviewer"`
	Decision      ReviewDecision `json:"decision"`
	Comment       string         `json:"comment"`
	CreatedAt     time.Time      `json:"created_at"`
}

func (r Review) Accepted() bool { return r.Decision == DecisionApproved }
