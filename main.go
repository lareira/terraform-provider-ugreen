// terraform-provider-ugreen serves the Terraform provider for UGREEN NAS
// devices running UGOS Pro.
package main

import (
	"context"
	"flag"
	"log"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"

	"github.com/lareira/terraform-provider-ugreen/internal/provider"
)

// version is set by goreleaser through -ldflags at release time.
var version = "dev"

func main() {
	var debug bool
	flag.BoolVar(&debug, "debug", false, "set to true to run the provider with support for debuggers like delve")
	flag.Parse()

	opts := providerserver.ServeOpts{
		// Address is the provider's Registry address; it must match the
		// namespace and type published to the Terraform Registry.
		Address: "registry.terraform.io/lareira/ugreen",
		Debug:   debug,
	}
	if err := providerserver.Serve(context.Background(), provider.New(version), opts); err != nil {
		log.Fatal(err.Error())
	}
}
