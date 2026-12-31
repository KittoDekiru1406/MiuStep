// Offline signing utility. Only the public verification key belongs in Git.
package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"
	"miustep/internal/update"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	if len(os.Args) != 3 && len(os.Args) != 5 {
		log.Fatal("usage: miustep-sign init KEY | sign KEY ASSETS NOTES")
	}
	keyPath := os.Args[2]
	if os.Args[1] == "init" && len(os.Args) == 3 {
		pub, key, err := ed25519.GenerateKey(rand.Reader)
		check(err)
		f, err := os.OpenFile(keyPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		check(err)
		_, err = f.Write(key.Seed())
		check(err)
		check(f.Close())
		fmt.Println(base64.StdEncoding.EncodeToString(pub))
		return
	}
	if os.Args[1] != "sign" || len(os.Args) != 5 {
		log.Fatal("expected sign KEY ASSETS NOTES")
	}
	st, err := os.Lstat(keyPath)
	check(err)
	if !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() != ed25519.SeedSize {
		log.Fatal("expected private seed file (0600)")
	}
	seed, err := os.ReadFile(keyPath)
	check(err)
	if len(seed) != ed25519.SeedSize {
		log.Fatal("invalid seed")
	}
	key := ed25519.NewKeyFromSeed(seed)
	if !bytes.Equal(key.Public().(ed25519.PublicKey), update.PublicKey()) {
		log.Fatal("wrong release key")
	}
	notes, err := os.ReadFile(os.Args[4])
	check(err)
	if len(notes) > 8192 || len(strings.TrimSpace(string(notes))) == 0 {
		log.Fatal("provide 1-8192 bytes of release notes")
	}
	m := update.Manifest{Version: update.Version, Notes: strings.TrimSpace(string(notes))}
	dir := os.Args[3]
	for _, target := range [][2]string{{"darwin", "arm64"}, {"windows", "amd64"}, {"windows", "arm64"}, {"windows", "386"}, {"linux", "amd64"}, {"linux", "arm64"}} {
		name := update.Filename(target[0], target[1])
		a, err := update.Digest(name, filepath.Join(dir, name))
		check(err)
		m.Assets = append(m.Assets, a)
	}
	data, err := update.Sign(m, key)
	check(err)
	check(os.WriteFile(filepath.Join(dir, update.ManifestName), data, 0644))
}
func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
