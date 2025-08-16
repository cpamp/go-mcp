package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/cpamp/go-mcp/server/models/initialize"
	"github.com/cpamp/go-mcp/server/models/jsonrpc"
	"github.com/cpamp/go-mcp/server/models/tools"
)

func MCPHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST supported for MCP JSON-RPC", http.StatusMethodNotAllowed)
		return
	}

	// Enable streaming response
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	dec := json.NewDecoder(r.Body)
	enc := json.NewEncoder(w)

	for {
		var req jsonrpc.Request
		if err := dec.Decode(&req); err != nil {
			return
		}

		switch req.Method {
		case "initialize":
			var p initialize.InitializeParams
			_ = json.Unmarshal(req.Params, &p)
			result := initialize.InitializeResult{
				ProtocolVersion: p.ProtocolVersion,
				Capabilities: map[string]interface{}{
					"tools": map[string]interface{}{},
				},
				Instructions: "You can call the 'echo' tool to repeat text back to you.",
				ServerInfo: initialize.ServerInfo{
					Name:    "go-mcp-http-demo",
					Version: "0.1.0",
				},
			}
			enc.Encode(jsonrpc.Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result:  result,
			})

		case "ping":
			enc.Encode(jsonrpc.Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result:  map[string]string{},
			})

		case "tools/list":
			result := tools.ToolsListResult{
				Tools: []tools.Tool{
					{
						Name:        "echo",
						Description: "Echoes back the provided text",
						InputSchema: map[string]interface{}{
							"type": "object",
							"properties": map[string]interface{}{
								"text": map[string]string{"type": "string"},
							},
							"required": []string{"text"},
						},
					},
				},
			}
			enc.Encode(jsonrpc.Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Result:  result,
			})

		case "tools/call":
			var p tools.ToolCallParams
			_ = json.Unmarshal(req.Params, &p)
			if p.Name == "echo" {
				txt, _ := p.Arguments["text"].(string)
				result := tools.ToolCallResult{
					Content: []map[string]string{{"type": "text", "text": txt}},
				}
				enc.Encode(jsonrpc.Response{
					JSONRPC: "2.0",
					ID:      req.ID,
					Result:  result,
				})
			} else {
				enc.Encode(jsonrpc.Response{
					JSONRPC: "2.0",
					ID:      req.ID,
					Error: &jsonrpc.RespError{
						Code:    -32601,
						Message: "Unknown tool",
					},
				})
			}

		default:
			enc.Encode(jsonrpc.Response{
				JSONRPC: "2.0",
				ID:      req.ID,
				Error: &jsonrpc.RespError{
					Code:    -32601,
					Message: "method not found",
				},
			})
		}
		flusher.Flush()
	}
}
