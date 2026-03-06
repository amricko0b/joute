package jsonrpc

type ErrorObject struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

var (
	ErrorInvalidRequest = ErrorObject{-32600, "Invalid Request", nil}
	ErrorMethodNotFound = ErrorObject{-32601, "Method not found", nil}
	ErrorInvalidParams  = ErrorObject{-32602, "Invalid params", nil}
	ErrorInternal       = ErrorObject{-32603, "Internal error", nil}
	ErrorParse          = ErrorObject{-32700, "Parse error", nil}
)
