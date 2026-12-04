package rationale

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// The sync check: the subtree directory holds exactly the tree of the br-rationale
// commit the project last synced to. The record file names that commit and its
// tree, and the check hashes the directory on disk as git hashes a tree, so that a
// local edit not yet sent back to br-rationale is noticed.

// SyncRecord is what the record file holds.
type SyncRecord struct {
	Commit string
	Tree   string
}

// ReadSyncRecord parses a record file: a "commit <hash>" line and a
// "tree <hash>" line.
func ReadSyncRecord(src string) (SyncRecord, error) {
	var r SyncRecord
	for _, line := range strings.Split(src, "\n") {
		f := strings.Fields(line)
		if len(f) != 2 {
			continue
		}
		switch f[0] {
		case "commit":
			r.Commit = f[1]
		case "tree":
			r.Tree = f[1]
		}
	}
	if len(r.Commit) != 40 || len(r.Tree) != 40 {
		return r, fmt.Errorf("the record needs a \"commit <40 hex>\" line and a \"tree <40 hex>\" line")
	}
	return r, nil
}

// TreeHash returns the hash git gives the tree of the directory dir, reading the
// files on disk. Each file is a blob, executable or not, and each symbolic link
// holds its target. A ".git" entry is left out.
func TreeHash(dir string) (string, error) {
	h, err := treeHash(dir)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h), nil
}

func treeHash(dir string) ([]byte, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	type item struct {
		mode, name, key string
		hash            []byte
	}
	var items []item
	for _, e := range entries {
		if e.Name() == ".git" {
			continue
		}
		p := filepath.Join(dir, e.Name())
		info, err := os.Lstat(p)
		if err != nil {
			return nil, err
		}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return nil, err
			}
			items = append(items, item{"120000", e.Name(), e.Name(), object("blob", []byte(target))})
		case info.IsDir():
			h, err := treeHash(p)
			if err != nil {
				return nil, err
			}
			if h == nil {
				continue // git holds no empty directory
			}
			items = append(items, item{"40000", e.Name(), e.Name() + "/", h})
		default:
			data, err := os.ReadFile(p)
			if err != nil {
				return nil, err
			}
			mode := "100644"
			if executable(runtime.GOOS, info.Mode(), data) {
				mode = "100755"
			}
			items = append(items, item{mode, e.Name(), e.Name(), object("blob", data)})
		}
	}
	if len(items) == 0 {
		return nil, nil
	}
	// git orders a tree's entries by name, comparing a directory as if its name
	// ended in "/".
	sort.Slice(items, func(i, j int) bool { return items[i].key < items[j].key })
	var b bytes.Buffer
	for _, it := range items {
		fmt.Fprintf(&b, "%s %s\x00", it.mode, it.name)
		b.Write(it.hash)
	}
	return object("tree", b.Bytes()), nil
}

// executable reports whether git holds a file as executable. Windows keeps no
// executable bit, and Git for Windows checks a file out without one, so there a
// file is taken as executable when it starts with "#!", as every executable file in
// br-rationale does and no other file does.
func executable(goos string, mode os.FileMode, data []byte) bool {
	if goos == "windows" {
		return bytes.HasPrefix(data, []byte("#!"))
	}
	return mode&0o100 != 0
}

func object(kind string, data []byte) []byte {
	h := sha1.New()
	fmt.Fprintf(h, "%s %d\x00", kind, len(data))
	h.Write(data)
	return h.Sum(nil)
}

// SyncProblems compares the subtree directory with the record.
func (c *Checker) SyncProblems() ([]string, error) {
	s := c.Cfg.Subtree
	if s == nil {
		return nil, nil
	}
	src, err := c.read(s.Record)
	if err != nil {
		return []string{fmt.Sprintf("%s is missing; after git subtree add or pull, run %s/bin/rationale record-sync", s.Record, s.Dir)}, nil
	}
	rec, err := ReadSyncRecord(string(src))
	if err != nil {
		return []string{fmt.Sprintf("%s: %v", s.Record, err)}, nil
	}
	got, err := TreeHash(filepath.Join(c.Root, filepath.FromSlash(s.Dir)))
	if err != nil {
		return nil, err
	}
	if got != rec.Tree {
		return []string{fmt.Sprintf("%s/ is not the tree of br-rationale %s, which %s records: it was edited here. Send the edit back with git subtree push and record the commit it makes with %s/bin/rationale record-sync, or undo it", s.Dir, rec.Commit[:12], s.Record, s.Dir)}, nil
	}
	return nil, nil
}
