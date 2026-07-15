package services

import (
	"database/sql"

	"github.com/agrisompo/customer-service/internal/models"
)

type NotificationService struct {
	db *sql.DB
}

func NewNotificationService(db *sql.DB) *NotificationService {
	return &NotificationService{
		db: db,
	}
}

func (s *NotificationService) GetNotifications(
	farmerID string,
) ([]models.Notification, error) {

	rows, err := s.db.Query(`
		SELECT
			id,
			farmer_id,
			title,
			message,
			is_read,
			created_at
		FROM notifications
		WHERE farmer_id=?
		ORDER BY created_at DESC
	`, farmerID)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var notifications []models.Notification

	for rows.Next() {

		var n models.Notification

		err := rows.Scan(
			&n.ID,
			&n.FarmerID,
			&n.Title,
			&n.Message,
			&n.IsRead,
			&n.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		notifications = append(notifications, n)
	}

	return notifications, nil
}

func (s *NotificationService) MarkAsRead(
	notificationID string,
) error {

	result, err := s.db.Exec(`
		UPDATE notifications
		SET is_read = 1
		WHERE id = ?
	`, notificationID)

	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (s *NotificationService) GetUnreadCount(
	farmerID string,
) (int, error) {

	var count int

	err := s.db.QueryRow(`
		SELECT COUNT(*)
		FROM notifications
		WHERE farmer_id = ?
		AND is_read = 0
	`, farmerID).Scan(&count)

	if err != nil {
		return 0, err
	}

	return count, nil
}

func (s *NotificationService) GetFarmerIDByUserID(userID string) (string, error) {
	var farmerID string

	err := s.db.QueryRow(
		`SELECT id FROM farmers WHERE user_id = ?`,
		userID,
	).Scan(&farmerID)

	if err != nil {
		return "", err
	}

	return farmerID, nil
}