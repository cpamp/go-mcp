package mcp

import (
	"errors"
	"fmt"
)

type NewMCPServerParams struct {
	OAuthEnabled          bool
	ResourceURI           string
	IntrospectionClientID string
	IntrospectionSecret   string
	Address               string
	MetadataURI           string
	IntrospectionURI      string
	HealthURI             string
	MCPURI                string
	SSEURI                string
}

func (p NewMCPServerParams) validate() (NewMCPServerParams, error) {
	if p.IntrospectionClientID == "" {
		return NewMCPServerParams{}, errors.New("IntrospectionClientID is required")
	}
	if p.IntrospectionSecret == "" {
		return NewMCPServerParams{}, errors.New("IntrospectionSecret is required")
	}
	if p.Address == "" {
		return NewMCPServerParams{}, errors.New("Address is required")
	}

	if p.ResourceURI == "" {
		p.ResourceURI = "/mcp"
	}
	if p.MetadataURI == "" {
		p.MetadataURI = "/.well-known/oauth-protected-resource"
	}
	if p.IntrospectionURI == "" {
		p.IntrospectionURI = "/introspect"
	}
	if p.HealthURI == "" {
		p.HealthURI = "/health"
	}
	if p.MCPURI == "" {
		p.MCPURI = "/mcp"
	}
	if p.SSEURI == "" {
		p.SSEURI = "/mcp/stream"
	}

	return p, nil
}

func NewMCPServer(p NewMCPServerParams) (MCPServer, error) {
	p, err := p.validate()
	if err != nil {
		return MCPServer{}, fmt.Errorf("MCPServerParam validation failed: %w", err)
	}

	return MCPServer{
		oAuthEnabled:          p.OAuthEnabled,
		introspectionURI:      p.IntrospectionURI,
		resourceURI:           p.ResourceURI,
		metadataURI:           p.MetadataURI,
		introspectionClientID: p.IntrospectionClientID,
		introspectionSecret:   p.IntrospectionSecret,
		address:               p.Address,
		healthURI:             p.HealthURI,
		mcpURI:                p.MCPURI,
		sseURI:                p.SSEURI,
	}, nil
}
