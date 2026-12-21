package manager

import (
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// WorkProgress counts a work step for each active commitment in project whose
// tracks contain workRef exactly (F-07, C-003: equality, never parsed).
func (s *Service) WorkProgress(tx *storage.Tx, project, workRef string, at time.Time) error {
	bucket := s.owned.In(tx)
	tracking, err := activeCommitments(bucket, project, func(r commitmentRecord) bool { return slices.Contains(r.Tracks, workRef) })
	for _, r := range tracking {
		if err == nil {
			err = noteProgress(bucket, r, at)
		}
	}
	return err
}

// Tagged counts a message tagged with commitment id (F-08). Another project's
// id is not_found; an ended commitment is state_conflict.
func (s *Service) Tagged(tx *storage.Tx, project, id string, at time.Time) error {
	bucket := s.owned.In(tx)
	r, err := loadCommitment(bucket, project, id)
	if err == nil && r.State != "active" {
		err = contract.Refuse(contract.CodeStateConflict)
	}
	if err != nil {
		return err
	}
	return noteProgress(bucket, r, at)
}

// noteProgress records progress at at. Unless paused, the clock restarts and any
// episode ends (stage none, keeping the episode count); a paused commitment
// records last_progress_at only and stays held until resume.
func noteProgress(bucket *storage.Bucket, r commitmentRecord, at time.Time) error {
	now := contract.FormatTime(at)
	r.LastProgressAt = &now
	if r.Pause == nil {
		r.Ladder = commitmentLadder{Stage: "none", Episode: r.Ladder.Episode, ClockStart: now}
	}
	return bucket.PutRecord(commitmentsFamily, []any{r.Project, r.ID}, r)
}
