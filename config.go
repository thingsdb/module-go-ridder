package main

import (
	"fmt"
	"net/http"
)

type config struct {
	RidderBaseUrl   *string `msgpack:"ridder_base_url"`
	RidderApiKey    *string `msgpack:"ridder_api_key"`
	ThingsdbToken   *string `msgpack:"thingsdb_token"`
	ThingsdbPort    *uint16 `msgpack:"thingsdb_port"`
	ThingsdbTimeout *uint16 `msgpack:"thingsdb_timeout"`
	SchemaScope     *string `msgpack:"schema_scope"`
}

func (c *config) setHeader(req *http.Request) {
	req.Header.Set("X-API-KEY", *cfg.RidderApiKey)
	req.Header.Set("User-Agent", "thingsdb-go-ridder/"+Version)
}

func (c *config) ensure() error {
	if cfg.RidderBaseUrl == nil {
		return fmt.Errorf("missing ridder_base_url")
	}

	if cfg.RidderApiKey == nil {
		return fmt.Errorf("missing ridder_api_key")
	}

	if cfg.ThingsdbPort == nil {
		cfg.ThingsdbPort = ptr(DefaultThingsdbPort)
	}

	if cfg.ThingsdbTimeout == nil {
		cfg.ThingsdbTimeout = ptr(DefaultThingsdbTimeout)
	}

	if cfg.SchemaScope == nil {
		cfg.SchemaScope = ptr(DefaultSchemaScope)
	}

	return nil
}
