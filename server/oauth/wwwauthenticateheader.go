package oauth

import (
	"fmt"
	"net/http"

	"github.com/cpamp/go-mcp/server"
	"github.com/cpamp/go-mcp/server/utils"
)

func wwwAuthenticateHeader(m server.MCPServerInterface, r *http.Request, errDesc string) string {
	base := utils.GetBaseURL(r)
	metaURL := fmt.Sprintf("%s%s", base, m.GetMetadataURI())
	// Not strictly standardized to include metadata URL, but per MCP requirement we point clients to it.
	// Keep it readable and parseable by humans/clients.
	return fmt.Sprintf(`Bearer realm="mcp", error="invalid_token", error_description="%s", metadata="%s"`, errDesc, metaURL)
}
