package services

import (
	"bytes"
	"encoding/json"
	"net/http"

	"github.com/Shiyas9961/product-service-go/internal/config"
)

func ValidateToken(token string) bool {
	payload := map[string]string{
		"token": token,
	}
	body, _ := json.Marshal(payload)

	resp, err := http.Post(
		config.AppConfig.AuthServiceURL + "/api/auth/validate",
		"application/json",
		bytes.NewBuffer(body),
	)

	if err != nil || resp.StatusCode != 200 {
		return false
	}

	return true
}