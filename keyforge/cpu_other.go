//go:build !amd64 || (!linux && !windows)

package keyforge

func cpuFlags() uint32           { return 0 }
func rdseedWord() (uint64, bool) { return 0, false }
func rdrandWord() (uint64, bool) { return 0, false }
