package utils

import (
	"net/http"

	"github.com/cpamp/go-mcp/server/models/jsonrpc"
)

func SendJSONRPCError(w http.ResponseWriter, id int, code int, msg string) {
	resp := jsonrpc.Response{
		JSONRPC: "2.0",
		ID:      id,
		Error:   &jsonrpc.RespError{Code: code, Message: msg},
	}
	SendJSON(w, http.StatusOK, resp)
}
