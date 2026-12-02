package main

import (
	"errors"
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	baseURL    string
	timeout    time.Duration
	httpClient *http.Client
	userAgent  string
	retries    int
}

type Option func(*Client) error

// WithTimeout задаёт таймаут HTTP-клиента.
func WithTimeout(d time.Duration) Option {
	return func(c *Client) error {
		if d <= 0 {
			return errors.New("timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}

// WithUserAgent задаёт User-Agent клиента.
func WithUserAgent(value string) Option {
	return func(c *Client) error {
		if value == "" {
			return errors.New("user agent must not be empty")
		}
		c.userAgent = value
		return nil
	}
}

// WithRetries задаёт число повторных попыток от 0 до 5.
func WithRetries(n int) Option {
	return func(c *Client) error {
		if n < 0 || n > 5 {
			return errors.New("retries must be between 0 and 5")
		}
		c.retries = n
		return nil
	}
}

// NewClient создаёт клиент с настройками по умолчанию и применяет opts.
func NewClient(baseURL string, opts ...Option) (*Client, error) {
	if baseURL == "" {
		return nil, errors.New("base URL must not be empty")
	}
	c := &Client{
		baseURL:   baseURL,
		timeout:   2 * time.Second,
		userAgent: "course-client/1.0",
	}
	for _, opt := range opts {
		if err := opt(c); err != nil {
			return nil, fmt.Errorf("apply option: %w", err)
		}
	}
	c.httpClient = &http.Client{Timeout: c.timeout}
	return c, nil
}

func main() {
	fmt.Println("=== Functional Options: настройки без длинного списка параметров ===")
	defaults, err := NewClient("https://api.example.com")
	if err != nil {
		panic(err)
	}
	fmt.Printf("Без опций: timeout=%s, agent=%s, retries=%d - значения по умолчанию.\n",
		defaults.httpClient.Timeout, defaults.userAgent, defaults.retries)

	client, err := NewClient(
		"https://api.example.com",
		WithTimeout(1500*time.Millisecond),
		WithRetries(2),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("С WithTimeout(1.5s) и WithRetries(2): timeout=%s, agent=%s, retries=%d.\n",
		client.httpClient.Timeout, client.userAgent, client.retries)
	fmt.Println("Две опции изменили свои поля; User-Agent остался по умолчанию.")

	_, err = NewClient("https://api.example.com", WithTimeout(0))
	fmt.Println("WithTimeout(0): конструктор отклонил конфигурацию:", err)
}
