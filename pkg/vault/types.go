package vault

// AuthResponse untuk response login approle
type AuthResponse struct {
	Auth struct {
		ClientToken string `json:"client_token"`
	} `json:"auth"`
}

// KVSecretResponse untuk response GET KV v2 secret
type KVSecretResponse struct {
	Data struct {
		Data map[string]interface{} `json:"data"`
	} `json:"data"`
}

// StaticDBCredsResponse untuk response static DB credentials
type StaticDBCredsResponse struct {
	Data struct {
		Username string `json:"username"`
		Password string `json:"password"`
	} `json:"data"`
}

// TransitEncryptResponse untuk response encrypt transit
type TransitEncryptResponse struct {
	Data struct {
		Ciphertext string `json:"ciphertext"`
	} `json:"data"`
}

// TransitDecryptResponse untuk response decrypt transit
type TransitDecryptResponse struct {
	Data struct {
		Plaintext string `json:"plaintext"`
	} `json:"data"`
}
