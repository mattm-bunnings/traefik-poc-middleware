package PocMiddleware

import (
	"context"
	"net/http"
	"strings"
)

// Config holds configuration to be passed to the plugin
type Config struct {
	DefaultPathBase string `yaml:"defaultPathBase"`
}

// CreateConfig populates the Config data object
func CreateConfig() *Config {
	return &Config{}
}

// Plugin holds the necessary components of a Traefik plugin
type Plugin struct {
	defaultPathBase string
	name            string
	next            http.Handler
}

// New instantiates and returns the required components used to handle a HTTP request
func New(ctx context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	if len(config.DefaultPathBase) == 0 {
		config.DefaultPathBase = "/"
	}

	return &Plugin{
		defaultPathBase: strings.TrimSpace(config.DefaultPathBase),
		name:            name,
		next:            next,
	}, nil
}

func (plugin *Plugin) ServeHTTP(rw http.ResponseWriter, req *http.Request) {

	originalURL := req.Header.Get("X-ORIGINAL-BASE-URL")
	if len(originalURL) == 0 {
		originalURL = req.URL.Scheme + "://" + req.Host + plugin.defaultPathBase
		req.Header.Set("X-ORIGINAL-BASE-URL", originalURL)
	}

	pathBase := req.Header.Get("X-Forwarded-PathBase")
	if len(pathBase) == 0 {
		pathBase = plugin.defaultPathBase
		req.Header.Set("X-Forwarded-PathBase", pathBase)
	}

	plugin.next.ServeHTTP(rw, req)
}
