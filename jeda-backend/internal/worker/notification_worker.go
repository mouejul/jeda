package worker

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"
	"jeda-backend/pkg/notification"
)

func SendContributionNotification(ctx context.Context, db *sqlx.DB, sender notification.NotificationSender, contributionID, status string) error {
	var userID string
	err := db.GetContext(ctx, &userID, "SELECT user_id FROM contributions WHERE id = $1", contributionID)
	if err != nil {
		return fmt.Errorf("failed to get user_id: %w", err)
	}

	title := "Contribution Update"
	body := fmt.Sprintf("Your contribution status has been updated to: %s", status)

	_, err = db.ExecContext(ctx, "INSERT INTO notifications (user_id, title, body) VALUES ($1, $2, $3)", userID, title, body)
	if err != nil {
		return fmt.Errorf("failed to insert notification: %w", err)
	}

	payload := map[string]string{
		"type":            "contribution",
		"contribution_id": contributionID,
		"status":          status,
	}

	return sender.Send(ctx, userID, title, body, payload)
}
