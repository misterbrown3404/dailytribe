package jobs

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
	"app/services"
	"app/verification"
)

type VerifyPact struct {
	VerificationID int64 `json:"verification_id"`
}

func (j VerifyPact) Handle(ctx context.Context) error {
	record, err := model.Find[models.Verification](ctx, j.VerificationID)
	if err != nil {
		return fmt.Errorf("jobs.VerifyPact: find verification %d: %w", j.VerificationID, err)
	}

	keyword := ""
	if record.GoalKeyword != nil {
		keyword = *record.GoalKeyword
	}

	result, err := services.From(ctx).Verifier.VerifyActivity(ctx, verification.Request{
		Provider:    record.Provider,
		Username:    record.Username,
		GoalKeyword: keyword,
	})
	if err != nil {
		return fmt.Errorf("jobs.VerifyPact: verify activity: %w", err)
	}

	now := date.Now(ctx)
	record.Confidence = result.Confidence
	record.Message = &result.Message
	record.VerifiedAt = &now
	if result.ExternalID != "" {
		record.ExternalID = &result.ExternalID
	}
	if result.Success {
		record.Status = "verified"
	} else {
		record.Status = "rejected"
	}

	return model.Save(ctx, &record)
}
