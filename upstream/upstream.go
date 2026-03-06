package upstream

type Config struct {
	Name string
	Mode Mode
}

type Mode string

const (
	ModeGateway  Mode = "gateway"
	ModeBalancer Mode = "balancer"
)
