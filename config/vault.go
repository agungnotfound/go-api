package config

import (
	"gitlab.spesolution.net/yogi.subekti/vault-project/pkg/database"
	"gitlab.spesolution.net/yogi.subekti/vault-project/pkg/vault"
)

func LoadConfigVault(vClient *vault.Client, roleID, secretID string) (*database.DBParams, error) {
	// login ke vault
	token, err := vClient.LoginWithAppRole(roleID, secretID)
	if err != nil {
		return nil, err
	}

	// ambil env config dari vault
	env, err := vClient.GetKVSecret(token, "kv/data/final-project")
	if err != nil {
		return nil, err
	}

	// ambil static DB creds
	username, password, err := vClient.GetStaticDBCreds(token, "database/static-creds/root")
	if err != nil {
		return nil, err
	}

	// build DB params
	dbParams := &database.DBParams{
		Username: username,
		Password: password,
		Host:     env["MYSQL_HOST"].(string),
		Port:     env["MYSQL_PORT"].(string),
		Name:     env["MYSQL_DATABASE"].(string),
	}

	return dbParams, nil
}
