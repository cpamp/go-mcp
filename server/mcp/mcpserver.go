package mcp

import (
	"log"
	"net/http"

	"github.com/cpamp/go-mcp/server"
	"github.com/cpamp/go-mcp/server/handlers"
	"github.com/cpamp/go-mcp/server/oauth"
)

type MCPServer struct {
	oAuthEnabled          bool
	introspectionClientID string
	introspectionSecret   string
	address               string
	resourceURI           string
	metadataURI           string
	introspectionURI      string
	mcpURI                string
	healthURI             string
	sseURI                string
}

var _ server.MCPServerInterface = MCPServer{}

func (m MCPServer) GetIntrospectionURI() string {
	return m.introspectionURI
}

func (m MCPServer) GetMetadataURI() string {
	return m.metadataURI
}

func (m MCPServer) GetOAuthEnabled() bool {
	return m.oAuthEnabled
}

func (m MCPServer) GetResourceURI() string {
	return m.resourceURI
}

func (m MCPServer) GetIntrospectionClientID() string {
	return m.introspectionClientID
}

func (m MCPServer) GetIntrospectionSecret() string {
	return m.introspectionSecret
}

func (m MCPServer) GetHealthURI() string {
	return m.healthURI
}

func (m MCPServer) ListenAndServe() error {
	if m.GetOAuthEnabled() {
		if m.GetIntrospectionURI() == "" {
			log.Println("WARNING: OAuth enabled but IntrospectionURI is empty. Set disable OAuth for local testing.")
		}
		if m.GetResourceURI() == "" {
			log.Println("WARNING: ResourceURI not set; audience/resource validation will be skipped.")
		}
	}

	mux := http.NewServeMux()
	mux.HandleFunc(m.GetMetadataURI(), handlers.MetadataHandler(m))
	mux.HandleFunc(m.healthURI, handlers.HealthHandler)
	mux.HandleFunc(m.mcpURI, handlers.MCPHandler)
	mux.HandleFunc(m.sseURI, handlers.SSEHandler)

	// Wrap with OAuth middleware
	handler := oauth.OAuthMiddleware(m, mux)

	log.Printf("MCP HTTP server listening on %s (oauth enabled=%v)\n", m.address, m.GetOAuthEnabled())
	if err := http.ListenAndServe(m.address, handler); err != nil {
		log.Fatal(err)
		return err
	}
	return nil
}
