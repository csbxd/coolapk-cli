package cli

import (
	_ "embed"
	"fmt"
	"io"
)

//go:embed openapi.yaml
var openapiSpec []byte

// printOpenAPI writes the bundled OpenAPI definition of the Coolapk API
// surface this CLI wraps.
func printOpenAPI(stdout io.Writer) error {
	_, err := stdout.Write(openapiSpec)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(stdout); err != nil {
		return err
	}
	return nil
}
