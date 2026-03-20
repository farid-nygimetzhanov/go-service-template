package handlers

import (
	"go-service-template/pkg/httpserverwrapper"
)

func HealthLive(c *httpserverwrapper.Context) error {
	return c.JSON(200, map[string]string{"status": "ok"})
}

func HealthReady(c *httpserverwrapper.Context) error {
	return c.JSON(200, map[string]string{"status": "ok"})
}
