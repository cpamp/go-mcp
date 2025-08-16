package server

type MCPServerInterface interface {
	GetOAuthEnabled() bool
	GetIntrospectionURI() string
	GetResourceURI() string
	GetMetadataURI() string
	GetIntrospectionClientID() string
	GetIntrospectionSecret() string
	GetHealthURI() string
}
