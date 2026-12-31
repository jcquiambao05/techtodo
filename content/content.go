// Package content holds the learning content inside the Go binary.
package content

import "embed"

// Files contains questions/*.yaml.
//
//go:embed questions/*.yaml
var Files embed.FS
