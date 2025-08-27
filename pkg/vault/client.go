package vault

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// Client is a reusable Vault client
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// NewClient initializes a new Vault client
func NewClient(baseURL string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(baseURL, "/"),
		HTTP:    &http.Client{},
	}
}

// LoginWithAppRole authenticates via AppRole and returns Vault token
func (vc *Client) LoginWithAppRole(roleID, secretID string) (string, error) {
	payload := map[string]string{
		"role_id":   roleID,
		"secret_id": secretID,
	}
	body, _ := json.Marshal(payload)

	resp, err := vc.HTTP.Post(vc.BaseURL+"/v1/auth/approle/login", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var authResp AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
		return "", err
	}

	return authResp.Auth.ClientToken, nil
}

// GetKVSecret retrieves secrets from Vault's KV v2
func (vc *Client) GetKVSecret(token, secretPath string) (map[string]interface{}, error) {
	req, _ := http.NewRequest("GET", vc.BaseURL+"/v1/"+secretPath, nil)
	req.Header.Add("X-Vault-Token", token)

	resp, err := vc.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var kvSecretResp KVSecretResponse

	if err := json.NewDecoder(resp.Body).Decode(&kvSecretResp); err != nil {
		return nil, err
	}

	return kvSecretResp.Data.Data, nil
}

// GetStaticDBCreds gets static DB credentials from Vault
func (vc *Client) GetStaticDBCreds(token, path string) (string, string, error) {
	req, _ := http.NewRequest("GET", vc.BaseURL+"/v1/"+path, nil)
	req.Header.Add("X-Vault-Token", token)

	resp, err := vc.HTTP.Do(req)
	if err != nil {
		return "", "", err
	}
	defer resp.Body.Close()

	var staticDBCredsResp StaticDBCredsResponse

	if err := json.NewDecoder(resp.Body).Decode(&staticDBCredsResp); err != nil {
		return "", "", err
	}

	return staticDBCredsResp.Data.Username, staticDBCredsResp.Data.Password, nil
}

// Encrypt uses Vault Transit to encrypt a plaintext
func (vc *Client) Encrypt(token, keyName, plaintext string) (string, error) {
	b64Text := base64.StdEncoding.EncodeToString([]byte(plaintext))

	payload := map[string]string{
		"plaintext": b64Text,
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", fmt.Sprintf("%s/v1/transit/encrypt/%s", vc.BaseURL, keyName), bytes.NewBuffer(body))
	req.Header.Add("X-Vault-Token", token)
	req.Header.Add("Content-Type", "application/json")

	resp, err := vc.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var transitEncryptResp TransitEncryptResponse
	if err := json.NewDecoder(resp.Body).Decode(&transitEncryptResp); err != nil {
		return "", err
	}

	return transitEncryptResp.Data.Ciphertext, nil
}

// Decrypt uses Vault Transit to decrypt ciphertext
func (vc *Client) Decrypt(token, keyName, ciphertext string) (string, error) {
	payload := map[string]string{
		"ciphertext": ciphertext,
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", fmt.Sprintf("%s/v1/transit/decrypt/%s", vc.BaseURL, keyName), bytes.NewBuffer(body))
	req.Header.Add("X-Vault-Token", token)
	req.Header.Add("Content-Type", "application/json")

	resp, err := vc.HTTP.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var transitDecryptResp TransitDecryptResponse
	if err := json.NewDecoder(resp.Body).Decode(&transitDecryptResp); err != nil {
		return "", err
	}

	decoded, err := base64.StdEncoding.DecodeString(transitDecryptResp.Data.Plaintext)
	if err != nil {
		return "", err
	}

	return string(decoded), nil
}
