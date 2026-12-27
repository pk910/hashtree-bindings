//go:build cgo && (linux || windows) && amd64

package hashtree

// cpuidex runs CPUID with EAX = leaf and ECX = sub (cpu_amd64.s).
func cpuidex(leaf, sub uint32) (eax, ebx, ecx, edx uint32)

// xgetbv0 reads XCR0, the register state the OS saves and restores
// (cpu_amd64.s). XGETBV faults unless CPUID.1:ECX[27] (OSXSAVE) is set.
func xgetbv0() uint64

// The instruction sets the wrapper dispatches on, read from CPUID once at
// package initialization. Each needs the OS to save the registers it uses:
// the YMM state for AVX, AVX2 and the SHA-NI path (VEX encoded), and the
// opmask and ZMM state on top for AVX-512.
//
//   - hasAVX:    AVX
//   - hasAVX2:   AVX2, BMI1 and BMI2
//   - hasAVX512: AVX512F and AVX512VL
//   - hasShani:  SHA and AVX
var hasAVX, hasAVX2, hasAVX512, hasShani = detectX86()

func detectX86() (avx, avx2, avx512, shani bool) {
	maxLeaf, _, _, _ := cpuidex(0, 0)
	if maxLeaf < 1 {
		return false, false, false, false
	}

	const (
		// CPUID.1:ECX
		xsave   = 1 << 26
		osxsave = 1 << 27
		avxBit  = 1 << 28

		// CPUID.7.0:EBX
		bmi1     = 1 << 3
		avx2Bit  = 1 << 5
		bmi2     = 1 << 8
		avx512f  = 1 << 16
		sha      = 1 << 29
		avx512vl = 1 << 31
	)

	// XCR0: bits 1 and 2 for the XMM and YMM state, 5 to 7 for the
	// opmask registers and the ZMM state.
	var osYMM, osZMM bool

	_, _, ecx, _ := cpuidex(1, 0)
	if ecx&(xsave|osxsave) == xsave|osxsave {
		xcr0 := xgetbv0()
		osYMM = xcr0&0x6 == 0x6
		osZMM = xcr0&0xe6 == 0xe6
	}

	avx = osYMM && ecx&avxBit != 0
	if maxLeaf < 7 {
		return avx, false, false, false
	}

	_, ebx, _, _ := cpuidex(7, 0)

	avx2 = avx && ebx&(avx2Bit|bmi1|bmi2) == avx2Bit|bmi1|bmi2
	avx512 = osZMM && ebx&(avx512f|avx512vl) == avx512f|avx512vl
	shani = avx && ebx&sha != 0

	return avx, avx2, avx512, shani
}
