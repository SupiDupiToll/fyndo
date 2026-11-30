// Package hexclave enthaelt die beiden Server-Aufrufe, die die Next-App ueber
// das Hexclave-SDK macht: Nutzersuche und transaktionale E-Mails.
//
// Beide laufen ueber die REST-API mit dem Secret-Server-Key. Die Verifikation
// von Access-Tokens passiert bewusst NICHT hier, sondern lokal in `internal/auth`.
package hexclave

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const defaultBaseURL = "https://api.hexclave.com/api/v1"

type Client struct {
	BaseURL   string
	ProjectID string
	SecretKey string
	HTTP      *http.Client
}

func New(projectID, secretKey string) *Client {
	return &Client{
		BaseURL:   defaultBaseURL,
		ProjectID: projectID,
		SecretKey: secretKey,
		HTTP:      &http.Client{Timeout: 10 * time.Second},
	}
}

type User struct {
	ID           string `json:"id"`
	DisplayName  string `json:"displayName"`
	PrimaryEmail string `json:"primaryEmail"`
}

func (c *Client) headers(request *http.Request) {
	request.Header.Set("X-Hexclave-Access-Type", "server")
	request.Header.Set("X-Hexclave-Project-Id", c.ProjectID)
	request.Header.Set("X-Hexclave-Secret-Server-Key", c.SecretKey)
}

// ListUsers sucht Nutzer (z. B. nach E-Mail) - entspricht `listUsers({query})`.
func (c *Client) ListUsers(ctx context.Context, query string, limit int) ([]User, error) {
	if c == nil || c.SecretKey == "" {
		return nil, fmt.Errorf("HEXCLAVE_SECRET_SERVER_KEY fehlt")
	}
	endpoint := fmt.Sprintf("%s/projects/%s/users?query=%s&limit=%d",
		c.BaseURL, url.PathEscape(c.ProjectID), url.QueryEscape(query), limit)

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	c.headers(request)

	response, err := c.HTTP.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return nil, fmt.Errorf("hexclave users: status %d", response.StatusCode)
	}

	var payload struct {
		Items []User `json:"items"`
		Users []User `json:"users"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return nil, err
	}
	if payload.Items != nil {
		return payload.Items, nil
	}
	return payload.Users, nil
}

// SendEmail entspricht `sendEmail({ userIds, subject, html, notificationCategoryName })`.
func (c *Client) SendEmail(ctx context.Context, userIDs []string, subject, html string) error {
	if c == nil || c.SecretKey == "" {
		return fmt.Errorf("HEXCLAVE_SECRET_SERVER_KEY fehlt")
	}
	body, err := json.Marshal(map[string]any{
		"user_ids":                   userIDs,
		"subject":                    subject,
		"html":                       html,
		"notification_category_name": "Transactional",
	})
	if err != nil {
		return err
	}

	endpoint := fmt.Sprintf("%s/projects/%s/emails/send", c.BaseURL, url.PathEscape(c.ProjectID))
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	c.headers(request)

	response, err := c.HTTP.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return fmt.Errorf("hexclave emails: status %d", response.StatusCode)
	}
	return nil
}
