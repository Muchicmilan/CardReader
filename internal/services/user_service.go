package services

import (
	"CardReaderBackend/internal/models"
	"database/sql"
	"fmt"
)

type UserService struct {
	DB *sql.DB
}

type UserServiceInterface interface {
	CreateUser(keycode string, name string) error
	GetUsers() ([]*models.User, error)
	DeleteUser(keycode string) error
	ActivateUser(keycode string) error
	DeactivateUser(keycode string) error
}

var _ UserServiceInterface = (*UserService)(nil)

func (s *UserService) CreateUser(keycode string, name string) error {
	if len(keycode) != 8 {
		return fmt.Errorf("keycode must be 8 characters long")
	}
	var exists bool
	err := s.DB.QueryRow("SELECT EXISTS(SELECT 1 FROM users WHERE keycode = $1)", keycode).Scan(&exists)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("user with keycode already exists")
	}

	_, err = s.DB.Exec("INSERT INTO users (keycode, name) VALUES ($1, $2)", keycode, name)

	return err
}

func (s *UserService) GetUsers() ([]*models.User, error) {
	rows, err := s.DB.Query("SELECT keycode, name, is_active FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*models.User

	for rows.Next() {
		u := &models.User{}
		err := rows.Scan(&u.Keycode, &u.Name, &u.IsActive)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (s *UserService) DeleteUser(keycode string) error {
	result, err := s.DB.Exec("DELETE FROM users WHERE keycode = $1", keycode)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}

func (s *UserService) DeactivateUser(keycode string) error {
	result, err := s.DB.Exec("UPDATE users SET is_active = false WHERE keycode = $1", keycode)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}

func (s *UserService) ActivateUser(keycode string) error {
	result, err := s.DB.Exec("UPDATE users SET is_active = true WHERE keycode = $1", keycode)
	if err != nil {
		return err
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("user not found")
	}
	return nil
}
