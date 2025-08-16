package utils

import (
	"net/http"

	"github.com/cpamp/go-mcp/server/models/jsonrpc"
)

func SendJSONRPCResult(w http.ResponseWriter, id int, result interface{}) {
	resp := jsonrpc.Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	}
	SendJSON(w, http.StatusOK, resp)
}
