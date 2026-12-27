//go:build cgo && linux && arm64

package hashtree

import _ "unsafe" // for go:linkname

// runtimeGetAuxv returns the auxiliary vector the kernel passed to the
// process, as the runtime read it at startup: pairs of tag and value.
//
//go:linkname runtimeGetAuxv runtime.getAuxv
func runtimeGetAuxv() []uintptr

// hasShani reports the SHA-256 instructions (FEAT_SHA256), from the SHA2
// bit of AT_HWCAP.
var hasShani = detectSHA2()

func detectSHA2() bool {
	const (
		atHWCAP   = 16
		hwcapSHA2 = 1 << 6
	)

	auxv := runtimeGetAuxv()
	for i := 0; i+1 < len(auxv); i += 2 {
		if auxv[i] == atHWCAP {
			return auxv[i+1]&hwcapSHA2 != 0
		}
	}

	return false
}
