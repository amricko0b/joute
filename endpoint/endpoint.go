package endpoint

import (
	"net/http"

	"github.com/amricko0b/joute"
	"github.com/amricko0b/joute/jsonrpc"
)

type Config struct {
	Path    string
	Methods []*MethodConfig
}

type MethodConfig struct {
	Name     string
	Upstream string
}

func New(config *Config, upstreamByName map[string]joute.Upstream) joute.Endpoint {
	upstreamNameBy := make(map[string]string)
	for _, method := range config.Methods {
		upstreamNameBy[method.Name] = method.Upstream
	}

	return &endpointHTTP{
		upstreamNameBy: upstreamNameBy,
		upstreamBy:     upstreamByName,
	}
}

func (ep *endpointHTTP) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	rpcRequest, err := jsonrpc.ReadRequestFrom(r.Body)
	if err != nil {
		respond(rw, "", nil, &jsonrpc.ErrorParse)
		return
	}

	upstreamName, ok := ep.upstreamNameBy[rpcRequest.Method]
	if !ok {
		respond(rw, rpcRequest.ID, nil, &jsonrpc.ErrorMethodNotFound)
		return
	}

	upstream := ep.upstreamBy[upstreamName]
	upstream.Handle(rpcRequest)

	respond(rw, rpcRequest.ID, nil, nil)
}

func respond(rw http.ResponseWriter, id string, result any, errorObject *jsonrpc.ErrorObject) {
	rw.WriteHeader(http.StatusOK)
	rw.Header().Set("Content-Type", "application/json")

	err := jsonrpc.NewResponse(id, result, errorObject).WriteTo(rw)
	if err != nil {
		http.Error(rw, err.Error(), http.StatusInternalServerError)
	}
}

type endpointHTTP struct {
	upstreamNameBy map[string]string
	upstreamBy     map[string]joute.Upstream
}
