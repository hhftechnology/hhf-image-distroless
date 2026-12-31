package main

import (
	"crypto/x509"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"strings"
	"time"
)

func require(ok bool, message string) {
	if !ok {
		panic(message)
	}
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
		require(errors.Is(err, fs.ErrNotExist), "unexpected tool: "+path)
	}
	manifest, err := os.ReadFile("/lib/apk/db/installed")
	require(err == nil, "expected package inventory")
	require(validPackageInventory(string(manifest)), "expected each selected package exactly once")
	release, err := os.ReadFile("/etc/os-release")
	require(err == nil && validAlpineIdentity(string(release)), "expected Alpine OS identity")
	info, err := os.Stat("/tmp")
	require(err == nil && info.Mode().Perm() == 0777 && info.Mode()&os.ModeSticky != 0, "expected sticky /tmp")
	require(os.WriteFile("/should-not-write", []byte("no"), 0600) != nil, "unexpected root filesystem write")
	if len(os.Args) == 2 && os.Args[1] == "writable-tmp" {
		require(os.WriteFile("/tmp/probe", []byte("yes"), 0600) == nil, "expected tmpfs write")
	} else {
		require(os.WriteFile("/tmp/probe", []byte("no"), 0600) != nil, "unexpected read-only tmp write")
	}
	fmt.Println("PASS: static runtime identity, CA roots, timezone, tool absence, and filesystem policy")
}

// validPackageInventory accepts only the three selected package names, each once.
func validPackageInventory(manifest string) bool {
	seen := map[string]bool{}
	for _, line := range strings.Split(manifest, "\n") {
		line = strings.TrimSuffix(line, "\r")
		name, found := strings.CutPrefix(line, "P:")
		if !found {
			continue
		}
		switch name {
		case "ca-certificates", "ca-certificates-bundle", "tzdata":
			if seen[name] {
				return false
			}
			seen[name] = true
		default:
			return false
		}
	}
	return len(seen) == 3
}

// validAlpineIdentity matches the complete ID field, not a substring of another field.
func validAlpineIdentity(release string) bool {
	found := false
	for _, line := range strings.Split(release, "\n") {
		line = strings.TrimSuffix(line, "\r")
		value, ok := strings.CutPrefix(line, "ID=")
		if !ok {
			continue
		}
		if found {
			return false
		}
		switch value {
		case "alpine", `"alpine"`, "'alpine'":
			found = true
		default:
			return false
		}
	}
	return found
}
