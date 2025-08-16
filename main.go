package main

import (
	"fmt"

	"github.com/cpamp/go-mcp/server/mcp"
)

func main() {
	var params = mcp.NewMCPServerParams{
		OAuthEnabled:          false,
		IntrospectionClientID: "a",
		IntrospectionSecret:   "abc",
		Address:               ":8080",
	}
	var s, err = mcp.NewMCPServer(params)
	if err != nil {
		fmt.Errorf("Error: %w", err)
		return
	}
	s.ListenAndServe()
}
