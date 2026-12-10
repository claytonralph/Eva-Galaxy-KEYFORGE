package keyforge

import "testing"

func TestWindowsPathPolicy(t *testing.T) {
	for _, p := range []string{`C:\Users\Alice\key.bin`, `d:/output/key.bin`, `output/key.bin`, `key.bin`, `C:\Unicode\日本語.bin`} {
		t.Run(p, func(t *testing.T) {
			if _, _, e := windowsPathParts(p); e != nil {
				t.Fatal(e)
			}
		})
	}
	for _, p := range []string{"", `C:foo`, `\foo`, `\\host\share\file`, `\\?\C:\key`, `\\.\PhysicalDrive0`, `C:\dir\..\key`, `C:\dir\.\key`, `C:\dir\key:stream`, `C:\dir\NUL.txt`, `C:\dir\COM¹.txt`, `C:\dir\LPT2 .txt`, `C:\dir\key.`, `C:\dir\key `, `C:\dir\\key`, `C:\dir\`, `foo?bar`, "abc\x00def", "\xff"} {
		t.Run(p, func(t *testing.T) {
			if _, _, e := windowsPathParts(p); e == nil {
				t.Fatal("accepted unsafe path")
			}
		})
	}
}
