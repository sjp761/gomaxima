package auth

import (
	"encoding/json"
	"maxima-cli/util"
	"os"
	"path/filepath"
)

var AuthStora AuthStorageType

type AuthStorageType struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    int64  `json:"expires_at"`
	UserID       string `json:"user_id"`
}

func ReadAuthStorage() (*AuthStorageType, error) {
	var data AuthStorageType

	contents, err := os.ReadFile(filepath.Join(util.Maxima_dir(), "auth.json"))
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(contents, &data); err != nil {
		return nil, err
	}

	return &data, nil
}
