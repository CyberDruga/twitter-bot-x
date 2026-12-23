package main

import (
	"os"

	"charm.land/log/v2"
)

func init() {
	if _, ok := os.LookupEnv("DEBUG"); ok {
		log.SetLevel(log.DebugLevel)
	}
}
