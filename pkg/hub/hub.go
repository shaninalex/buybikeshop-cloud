package hub

import (
	"errors"
)

var (
	ErrUnknownClient = errors.New("unknown client")
)

type ApiClient interface {
	Type() ClientType
}

type ClientHub struct {
	name    string
	clients []ApiClient
}

func NewClientHub(
	name string,
) *ClientHub {
	return &ClientHub{
		name:    name,
		clients: make([]ApiClient, 0),
	}
}

func (s *ClientHub) Name() string { return s.name }

type ClientType string

func (s *ClientHub) RegisterClients(cls ...ApiClient) {
	s.clients = cls
}
