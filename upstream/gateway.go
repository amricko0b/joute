package upstream

import (
	"log"

	"github.com/amricko0b/joute"
	"github.com/amricko0b/joute/jsonrpc"
)

func NewGateway(config *Config) joute.Upstream {
	return &upstreamGateway{}
}

func (u *upstreamGateway) Handle(rpcRequest *jsonrpc.Request) {
	log.Printf("%s called (%s) on gateway", rpcRequest.Method, rpcRequest.ID)
}

type upstreamGateway struct {
}
