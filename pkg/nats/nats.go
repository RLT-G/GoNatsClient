package nats_client

import (
	"time"

	"github.com/nats-io/nats.go"
)

type Client struct {
	conn *nats.Conn
}

func New(url string) (*Client, error) {
	conn, err := nats.Connect(url)
	if err != nil {
		return nil, err
	}

	nc := &Client{
		conn: conn,
	}

	return nc, nil
}

func (nc *Client) Publish(subject string, data []byte) error {
	return nc.conn.Publish(subject, data)
}

func (nc *Client) Subscribe(subject string, handler nats.MsgHandler) error {
	_, err := nc.conn.Subscribe(subject, handler)
	if err != nil {
		return err
	}

	return nil
}

func (c *Client) Request(subject string, data []byte, timeout time.Duration) (*nats.Msg, error) {
	return c.conn.Request(subject, data, timeout)
}
