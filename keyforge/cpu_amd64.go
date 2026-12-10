//go:build amd64 && (linux || windows)

package keyforge

func cpuFlags() uint32
func rdseedWord() (value uint64, ok bool)
func rdrandWord() (value uint64, ok bool)
