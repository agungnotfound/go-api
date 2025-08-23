package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"gitlab.spesolution.net/yogi.subekti/vault-project/config"
	"gitlab.spesolution.net/yogi.subekti/vault-project/pkg/log"
)

func Connect(cfg config.Config) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s)/%s?parseTime=true",
		cfg.User, cfg.Password, cfg.Host, cfg.Database)

	log.Logger.Infoln("[DATABASE] Connecting to DB ")
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Logger.Errorln("[DATABASE] Failed to connect to DB " + err.Error())
		return nil, err

	}
	if err := db.Ping(); err != nil {
		log.Logger.Errorln("[DATABASE] Failed to ping DB " + err.Error())
		return nil, err
	}

	log.Logger.Infoln("[DATABASE] Connected to MySQL Successfully")
	return db, nil
}
