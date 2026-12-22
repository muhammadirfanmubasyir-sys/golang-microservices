package discovery

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/muhammadirfanmubasyir-sys/golang-microservices/internal/auth"
)

type Client struct {
	baseURL string
	secret  string
	service string
	http    *http.Client
}

func NewClient(baseURL, secret, service string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		secret:  secret,
		service: service,
		http:    &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *Client) Register(ctx context.Context, name, endpoint string) error {
	body, err := json.Marshal(map[string]string{"name": name, "url": endpoint})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/services", bytes.NewReader(body))
	if err != nil {
		return err
	}
	token, err := auth.NewToken(c.secret, "service", c.service, time.Minute)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("register service %q: %w", name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("register service %q: discovery returned %s", name, resp.Status)
	}
	return nil
}

func (c *Client) Resolve(ctx context.Context, name string) (string, error) {
	target := c.baseURL + "/services/" + url.PathEscape(name)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return "", err
	}
	token, err := auth.NewToken(c.secret, "service", c.service, time.Minute)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := c.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("resolve service %q: %w", name, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("resolve service %q: discovery returned %s", name, resp.Status)
	}
	var result struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("decode service %q endpoint: %w", name, err)
	}
	return strings.TrimRight(result.URL, "/"), nil
}
