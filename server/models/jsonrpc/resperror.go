package jsonrpc

type RespError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
