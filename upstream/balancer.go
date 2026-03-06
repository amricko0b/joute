package upstream

import (
	"log"

	"github.com/amricko0b/joute"
	"github.com/amricko0b/joute/jsonrpc"
)

func NewBalancer(config *Config) joute.Upstream {
	return &upstreamBalancer{}
}

func (u *upstreamBalancer) Handle(rpcRequest *jsonrpc.Request) {
	log.Printf("%s called (%s) on balancer", rpcRequest.Method, rpcRequest.ID)
}

type upstreamBalancer struct {
}
