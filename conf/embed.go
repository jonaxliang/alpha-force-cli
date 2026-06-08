package conf

import _ "embed"

// DefaultYAML is compiled into the alpha-force binary.
//
//go:embed conf.yaml
var DefaultYAML []byte
