package main

import (
 "context"
 "fmt"
 "os"
 "path/filepath"
 k "github.com/claytonralph/Eva-Galaxy-KEYFORGE/sdk/go/keyforge"
)

func check(err error) { if err != nil { panic(err) } }
func main() {
 ctx:=context.Background()
 d,err:=os.MkdirTemp("","kf-sdk-"); check(err); defer os.RemoveAll(d)
 for _,bits:=range []int{256,512,1024} {
  p:=filepath.Join(d,fmt.Sprintf("%d.bin",bits))
  check(k.GenerateFile(ctx,"os",bits,p))
  st,err:=os.Stat(p); check(err); if st.Size()!=int64(bits/8) {panic("wrong size")}
  if k.GenerateFile(ctx,"os",bits,p)==nil {panic("overwrite accepted")}
  b,err:=k.GenerateOS(ctx,bits);check(err);if len(b)!=bits/8 {panic("wrong in-memory size")};clear(b)
 }
 if k.GenerateFile(ctx,"hybrid-experimental",256,filepath.Join(d,"hybrid.bin"))==nil {panic("hybrid unexpectedly enabled")}
 fmt.Println("PASS: Go SDK three sizes, no-overwrite, hybrid locked")
}
