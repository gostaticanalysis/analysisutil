//go:build go1.22
// +build go1.22

package analysisutil

import "go/types"

func unalias(t types.Type) types.Type {
	return types.Unalias(t)
}
