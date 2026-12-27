//go:build cgo && darwin && arm64
// +build cgo,darwin,arm64

package hashtree

import (
	// link to the static library via cgo
	_ "github.com/pk910/hashtree-bindings/cgo"
)

//go:noescape
func HashtreeHash(output *byte, input *byte, count uint64)

// hasShani reports the SHA-256 instructions (FEAT_SHA256), which every
// Apple silicon core has.
var hasShani = true

func init() {
	supportedCPU = true
	hashtreeHash = HashtreeHash
}
