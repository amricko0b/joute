package main

import (
	"log"
	"net/http"

	"github.com/amricko0b/joute"
	"github.com/amricko0b/joute/endpoint"
	"github.com/amricko0b/joute/upstream"
	"github.com/spf13/viper"
)

type Config struct {
	Endpoints []*endpoint.Config
	Upstreams []*upstream.Config
}

func main() {
	viper.SetConfigName("joute")
	viper.AddConfigPath(".")
	viper.AddConfigPath("configs")

	err := viper.ReadInConfig()
	if err != nil {
		log.Panicf("unable to read config: %s", err.Error())
	}

	var config Config
	err = viper.Unmarshal(&config)
	if err != nil {
		log.Panicf("unable to unmarshall config: %s", err.Error())
	}

	upstreamByName := make(map[string]joute.Upstream)
	for _, u := range config.Upstreams {
		switch u.Mode {
		case upstream.ModeBalancer:
			upstreamByName[u.Name] = upstream.NewBalancer(u)
		case upstream.ModeGateway:
			upstreamByName[u.Name] = upstream.NewGateway(u)
		}

		log.Printf("registered upstream: %s (%s)", u.Name, u.Mode)
	}

	for _, e := range config.Endpoints {
		ep := endpoint.New(e, upstreamByName)
		http.Handle(e.Path, ep)
		log.Printf("registered endpoint: %s", e.Path)

		for _, m := range e.Methods {
			log.Printf("\tregistered method: %s targeted to %s", m.Name, m.Upstream)
		}
	}

	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Panicf("unable to start joute: %s", err.Error())
	}
}
