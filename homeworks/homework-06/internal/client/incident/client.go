package incident

import (
	"context"

	"homework06/internal/contract"
)

type Client struct{}

func New(address string) (*Client, error) {
	return &Client{}, nil
}

func (c *Client) Close() error {
	return nil
}

func notImplemented() error {
	return &contract.Error{Code: "Unavailable", Message: "grpc client is not implemented"}
}

func (c *Client) Create(ctx context.Context, title, service string) (*contract.Incident, error) {
	return nil, notImplemented()
}

func (c *Client) Get(ctx context.Context, id string) (*contract.Incident, error) {
	return nil, notImplemented()
}

func (c *Client) Assign(ctx context.Context, id, user string) (*contract.Incident, error) {
	return nil, notImplemented()
}

func (c *Client) ChangeStatus(ctx context.Context, id, status string) (*contract.Incident, error) {
	return nil, notImplemented()
}
