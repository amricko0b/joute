package jsonrpc

import (
	"encoding/json"
	"io"
)

type Request struct {
	JSONRPC string `json:"jsonrpc"`
	ID      string `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

type Response struct {
	JSONRPC string       `json:"jsonrpc"`
	ID      string       `json:"id"`
	Result  any          `json:"result"`
	Error   *ErrorObject `json:"error"`
}

func ReadRequestFrom(reader io.ReadCloser) (*Request, error) {
	var msg Request
	err := json.NewDecoder(reader).Decode(&msg)
	return &msg, err
}

func NewResponse(id string, result any, errorObject *ErrorObject) *Response {
	return &Response{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
		Error:   errorObject,
	}
}

func (r *Response) WriteTo(writer io.Writer) error {
	return json.NewEncoder(writer).Encode(r)
}
