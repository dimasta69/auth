package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"sso/internal/domain/models"

	_ "modernc.org/sqlite"
)


type Storage struct {
	db *sql.DB
} 

func New(storagePath string) (*Storage, error) {
	const op = "storage.sqlite.New"

	db, err := sql.Open("sqlite", storagePath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}
	return &Storage{db: db}, nil
}

func (s *Storage) SaveUser(ctx context.Context, email string, passHash []byte) (int64, error) {
	var op = "storage.sqlite.SaveUser"

	stmt, err := s.db.Prepare("INSERT INTO user(email, pass_hash) VALUES(?, ?)") 

	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	res, err := stmt.ExecContext(ctx, email, passHash)
	if err != nil {
        return 0, fmt.Errorf("%s: %w", op, err)
    }

	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}

	return id, nil 
}

func (s *Storage) User(ctx context.Context, email string) (models.User, error) {
	var op = "storage.sqlite.User"

	stmt, err := s.db.Prepare("SELECT id, email, pass_hash FROM user WHERE email = ?")
	if err != nil {
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}
	row := stmt.QueryRowContext(ctx, email)

	var user models.User

	err = row.Scan(&user.ID, &user.Email, &user.PassHash)

	if err != nil {
		return models.User{}, fmt.Errorf("%s: %w", op, err)
	}

	return user, nil 
}

func (s *Storage) App(ctx context.Context, id int64) (models.App, error) {
	var op = "storage.sqlite.App"

	stmt, err := s.db.Prepare("SELECT id, name, secret FROM apps WHERE id = ?")
	if err != nil {
        return models.App{}, fmt.Errorf("%s: %w", op, err)
    }

	row := stmt.QueryRowContext(ctx, id)

	var app models.App
	err = row.Scan(&app.ID, &app.Name, &app.Secret)
	if err != nil {
		return models.App{}, err
	}

	return app, nil
}