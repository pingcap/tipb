//+build tools

package tipb

import (
	_ "github.com/gogo/protobuf/protoc-gen-gofast"
	_ "github.com/nilslice/protolock/cmd/protolock"
	_ "golang.org/x/tools/cmd/goimports"
)
