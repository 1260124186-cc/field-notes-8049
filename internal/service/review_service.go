package service

import (
	"example.com/field-notes/internal/model"
	"fmt"
	"strings"
)

func (s *ObservationService) ReviewObservation(observationID, reviewer string, decision model.ReviewDecision, comment string) (model.Review, error) {
	item, err := s.observations.Get(observationID)
	if err != nil {
		// 用 %w 保留 sentinel，复核未知观测时需可被上层识别
		return model.Review{}, fmt.Errorf("review observation: %w", err)
	}
	reviewer = strings.TrimSpace(reviewer)
	if reviewer == "" || (decision != model.DecisionApproved && decision != model.DecisionNeedsData) {
		return model.Review{}, model.ErrInvalid
	}
	review := model.Review{ID: s.next("rev"), ObservationID: observationID, Reviewer: reviewer, Decision: decision, Comment: strings.TrimSpace(comment), CreatedAt: s.clock()}
	if err := s.reviews.Save(review); err != nil {
		return model.Review{}, err
	}
	item.Status = model.StatusReviewed
	item.UpdatedAt = review.CreatedAt
	if err := s.observations.Update(item); err != nil {
		return model.Review{}, err
	}
	s.events.Append(model.NewEvent(s.next("evt"), model.EventReviewed, item.ID, review.CreatedAt))
	return review, nil
}

func (s *ObservationService) LatestReview(observationID string) (model.Review, bool) {
	return s.reviews.LatestFor(observationID)
}

func (s *ObservationService) EventCount() int { return s.events.Size() }
