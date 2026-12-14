package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/GousbyJr/Platform-Engineering-Portfolio/bootcamp/week01/lesson01/internal/registry"
)

func main() {
	name := flag.String("name", "", "application name")
	owner := flag.String("owner", "", "owning team")
	replicas := flag.Int("replicas", 1, "requested replicas")
	flag.Parse()

	app := registry.Application{Name: *name, Owner: *owner, Replicas: *replicas}
	if err := registry.Validate(app); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(app); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
