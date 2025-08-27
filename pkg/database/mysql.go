package database

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"gitlab.spesolution.net/yogi.subekti/vault-project/pkg/log"
)

type DBParams struct {
	Username, Password, Host, Port, Name string
}

func Connect(params *DBParams) (*sql.DB, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		params.Username, params.Password, params.Host, params.Port, params.Name)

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
