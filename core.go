package joute

import (
	"net/http"

	"github.com/amricko0b/joute/jsonrpc"
)

type Endpoint interface {
	http.Handler
}

type Upstream interface {
	Handle(*jsonrpc.Request)
}
