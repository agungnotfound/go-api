package user

import (
	"database/sql"
)

type mysqlUserRepository struct {
	db *sql.DB
}

func NewMySQLUserRepository(db *sql.DB) Repository {
	return &mysqlUserRepository{db: db}
}

func (r *mysqlUserRepository) GetAll() ([]User, error) {
	rows, err := r.db.Query("SELECT id, password, name, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}
