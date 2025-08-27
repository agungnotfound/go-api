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
	rows, err := r.db.Query("SELECT id, name, password, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Password, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *mysqlUserRepository) GetByID(id int64) (*User, error) {
	row := r.db.QueryRow("SELECT id, name, password, email FROM users WHERE id = ?", id)

	var u User
	if err := row.Scan(&u.ID, &u.Name, &u.Password, &u.Email); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *mysqlUserRepository) Create(u *User) error {
	_, err := r.db.Exec("INSERT INTO users(name, password, email) VALUES(?, ?, ?)", u.Name, u.Password, u.Email)
	return err
}
