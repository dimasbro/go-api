package main

import (
	"database/sql"
	"time"
)

type User struct {
	ID        int        `json:"id"`
	Name      string     `json:"name"`
	Email     string     `json:"email"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}

// Get all users (Soft Delete filter)
func GetAllUsers(db *sql.DB) ([]User, error) {
	rows, err := db.Query("SELECT id, name, email, created_at, updated_at FROM users WHERE deleted_at IS NULL")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

// Create User
func CreateUser(db *sql.DB, u User) error {
	query := `INSERT INTO users (name, email) VALUES ($1, $2)`
	_, err := db.Exec(query, u.Name, u.Email)
	return err
}

// Update User
func UpdateUser(db *sql.DB, id string, u User) error {
	query := `UPDATE users SET name=$1, email=$2, updated_at=NOW() WHERE id=$3 AND deleted_at IS NULL`
	_, err := db.Exec(query, u.Name, u.Email, id)
	return err
}

// Soft Delete User
func SoftDeleteUser(db *sql.DB, id string) error {
	query := `UPDATE users SET deleted_at=NOW() WHERE id=$1`
	_, err := db.Exec(query, id)
	return err
}

// GetUserByID retrieves a single user by ID, respecting soft delete.
func GetUserByID(db *sql.DB, id string) (User, error) {
	var u User
	// Note: We are not scanning DeletedAt here as it's NULL for active users.
	// If we needed to retrieve soft-deleted users, we'd adjust the query and scan.
	query := `SELECT id, name, email, created_at, updated_at FROM users WHERE id=$1 AND deleted_at IS NULL`
	err := db.QueryRow(query, id).Scan(&u.ID, &u.Name, &u.Email, &u.CreatedAt, &u.UpdatedAt)
	if err != nil {
		return User{}, err
	}
	return u, nil
}
