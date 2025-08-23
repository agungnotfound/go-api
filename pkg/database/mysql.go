package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"gitlab.spesolution.net/yogi.subekti/vault-project/config"
)

func Connect(cfg config.Config) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?parseTime=true",
		cfg.User, cfg.Password, cfg.Host, cfg.Database)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, err

	}
	return db, nil
}
