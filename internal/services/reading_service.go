package services

import (
	"CardReaderBackend/internal/models"
	"database/sql"
	"fmt"
	"log"
)

type ReadingService struct {
	DB *sql.DB
}

type ReadingServiceInterface interface {
	CreateReadings(keycode string, mac string, succeeded bool) error
	ValidateKeycode(keycode string) bool
	GetReadings(limit, offset int) ([]*models.Reading, error)
}

var _ ReadingServiceInterface = (*ReadingService)(nil)

func (rs *ReadingService) CreateReadings(keycode string, mac string, succeeded bool) error {
	if len(keycode) != 8 {
		return fmt.Errorf("keycode must be 8 characters long")
	}

	_, err := rs.DB.Exec(
		"INSERT INTO readings (keycode, mac, succeeded) VALUES ($1, $2, $3)",
		keycode, mac, succeeded,
	)
	return err
}
func (rs *ReadingService) ValidateKeycode(keycode string) bool {
	var exists bool
	err := rs.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE keycode = $1 AND is_active = true)", keycode).Scan(&exists)

	if err != nil {
		log.Println("DB query error:", err)
		return false
	}
	return exists
}

func (rs *ReadingService) GetReadings(limit, offset int) ([]*models.Reading, error) {
	rows, err := rs.DB.Query("SELECT keycode,timestamp,mac,succeeded FROM readings ORDER BY timestamp DESC LIMIT $1 OFFSET $2", limit, offset)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var readings []*models.Reading

	for rows.Next() {
		r := &models.Reading{}
		err := rows.Scan(&r.Keycode, &r.Timestamp, &r.Mac, &r.Succeeded)
		if err != nil {
			return nil, err
		}
		readings = append(readings, r)
	}
	return readings, nil
}
