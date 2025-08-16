package handlers

import (
	"net/http"

	"github.com/cpamp/go-mcp/server"
	"github.com/cpamp/go-mcp/server/utils"
)

func MetadataHandler(m server.MCPServerInterface) func(http.ResponseWriter, *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		base := utils.GetBaseURL(r)
		meta := map[string]interface{}{
			"resource_server": map[string]interface{}{
				"issuer":                 base,
				"introspection_endpoint": m.GetIntrospectionURI(),
				"introspection_endpoint_auth_methods_supported": []string{"client_secret_basic"},
				"resource": m.GetResourceURI(),
			},
		}
		utils.SendJSON(w, http.StatusOK, meta)
	}
}
