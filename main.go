package main

import (
	"context"
	"flag"
	"github.com/MichaelFraser99/terraform-provider-discord-application/internal/provider"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
)

var (
	version string = "0.2.0"
)

// Provider documentation generation.
//go:generate go run github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs generate --provider-name discord-application

func main() {
	var debug bool
	var v bool

	flag.BoolVar(&v, "version", false, "returns the version of the provider")
	flag.BoolVar(&v, "v", false, "returns the version of the provider")
	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	if v {
		log.Printf("Version: %s", version)
		return
	}

	opts := providerserver.ServeOpts{
		Address: "registry.terraform.io/MichaelFraser99/discord-application",
		Debug:   debug,
	}

	err := providerserver.Serve(context.Background(), provider.New(version), opts)

	if err != nil {
		log.Fatal(err.Error())
	}
}
