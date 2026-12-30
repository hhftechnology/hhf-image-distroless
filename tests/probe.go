package main

import (
 "crypto/x509"
 "errors"
 "fmt"
 "io/fs"
 "os"
 "os/user"
 "time"
)

func require(ok bool, message string) {
 if !ok { panic(message) }
}

func main() {
 require(os.Geteuid() == 1000 && os.Getegid() == 1000, "expected uid/gid 1000")
 u, err := user.Current()
 require(err == nil && u.Username == "docker", "expected docker user in passwd")
 certs, err := x509.SystemCertPool()
 require(err == nil && len(certs.Subjects()) > 0, "expected system certificates")
 zone, err := time.LoadLocation("Asia/Kolkata")
 require(err == nil && zone.String() == "Asia/Kolkata", "expected timezone data")
 for _, path := range []string{"/bin/sh", "/bin/bash", "/sbin/apk", "/usr/bin/git"} {
  _, err := os.Stat(path)
  require(errors.Is(err, fs.ErrNotExist), "unexpected tool: " + path)
 }
 info, err := os.Stat("/tmp")
 require(err == nil && info.Mode().Perm() == 0777 && info.Mode() & os.ModeSticky != 0, "expected sticky /tmp")
 require(os.WriteFile("/should-not-write", []byte("no"), 0600) != nil, "unexpected root filesystem write")
 if len(os.Args) == 2 && os.Args[1] == "writable-tmp" {
  require(os.WriteFile("/tmp/probe", []byte("yes"), 0600) == nil, "expected tmpfs write")
 } else {
  require(os.WriteFile("/tmp/probe", []byte("no"), 0600) != nil, "unexpected read-only tmp write")
 }
 fmt.Println("PASS: static runtime identity, CA roots, timezone, tool absence, and filesystem policy")
}
