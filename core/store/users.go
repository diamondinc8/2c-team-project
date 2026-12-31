package store

import (
	"2c-team-project/core/models"
	"database/sql"
	"fmt"
)

func GetUserByID(db *sql.DB, id int64) (*models.User, error) {
	fmt.Println("IN GETUSERBYID")
	user := &models.User{}

	err := db.QueryRow(`
        SELECT id, username, email, hashed_password, created_at, updated_at
        FROM users
        WHERE id = $1
    `, id).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.HashedPassword,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	fmt.Println("AFTER")
	fmt.Println(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	return user, nil
}
