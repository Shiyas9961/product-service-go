package services

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/Shiyas9961/product-service-go/internal/config"
)

func ValidateToken(token string) bool {
	payload := map[string]string{
		"token": strings.TrimSpace(token),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return false
	}

	client := &http.Client{
		Timeout: 3 * time.Second,
	}

	req, err := http.NewRequest(
		http.MethodPost,
		config.AppConfig.AuthServiceURL+"/api/auth/validate",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return false
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK
}
