package main

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"unicode/utf8"
)

// Only the operator selects the Git directory. The judge sees two aliases,
// never a working tree, arbitrary revisions or a command line.
type snapshot struct {
	dir  string
	revs map[string]string
}

func (s snapshot) git(args ...string) ([]byte, error) {
	// Otherwise Git can apply .gitattributes from the harness working directory.
	cmd := exec.Command("git", append([]string{"--git-dir=.", "--bare", "--no-replace-objects", "--no-lazy-fetch"}, args...)...)
	cmd.Dir = s.dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_NOSYSTEM=1", "GIT_ALLOW_PROTOCOL="}
	return cmd.Output()
}

func (s snapshot) diff() (string, error) {
	if s.dir == "" {
		return "", errors.New("set QUINCE_BENCH_REPO to the local bare repository or .git directory")
	}
	for name, rev := range s.revs {
		if _, err := hex.DecodeString(rev); err != nil || (len(rev) != 40 && len(rev) != 64) {
			return "", fmt.Errorf("expected a full commit ID for %s", name)
		}
		id, err := s.git("rev-parse", "--verify", rev+"^{commit}")
		if err != nil || strings.TrimSpace(string(id)) != rev {
			return "", fmt.Errorf("%s commit %s unavailable in QUINCE_BENCH_REPO", name, rev)
		}
	}
	base, head := s.revs["base"], s.revs["head"]
	// An ordinary diff can succeed even when unchanged blobs are missing.
	objects, err := s.git("rev-list", "--objects", "--no-object-names", "--missing=print", base+"^{tree}", head+"^{tree}", "--")
	if err != nil || bytes.ContainsRune(objects, '?') {
		return "", errors.New("need complete local base and head trees")
	}
	diff, err := s.git("diff", "--no-ext-diff", "--no-textconv", "--no-color", base, head, "--")
	if err != nil || len(diff) == 0 {
		return "", errors.New("expected a nonempty diff between base and head")
	}
	return strings.ToValidUTF8(string(diff), "\uFFFD"), nil
}

type lookup struct {
	Revision, Path, Search string
	Offset                 int
}

type page struct {
	Text string `json:"text"`
	Next int    `json:"next_offset,omitempty"`
}

func (s snapshot) file(rev, path string) ([]byte, error) {
	if !fs.ValidPath(path) || path == "." {
		return nil, errors.New("expected a repository-relative file path")
	}
	return s.git("cat-file", "blob", rev+":"+path)
}

func (s snapshot) lookup(q lookup) (page, error) {
	rev, ok := s.revs[q.Revision]
	if !ok || q.Offset < 0 || (q.Path != "" && q.Search != "") {
		return page{}, errors.New("expected base or head, a nonnegative offset and at most one of path or search")
	}
	var data []byte
	var err error
	switch {
	case q.Path != "":
		data, err = s.file(rev, q.Path)
		if err != nil {
			return page{Text: "File unavailable at this revision."}, nil
		}
	case q.Search != "":
		data, err = s.git("grep", "--no-textconv", "--no-recurse-submodules", "--no-color", "-n", "-I", "-F", "-e", q.Search, rev, "--")
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 1 {
			return page{}, nil // No matches.
		}
		matches := data[:0]
		for line := range bytes.Lines(data) {
			matches = append(matches, bytes.TrimPrefix(line, []byte(rev+":"))...)
		}
		data = matches
	default:
		data, err = s.git("ls-tree", "-r", "--name-only", rev)
	}
	if err != nil {
		return page{}, fmt.Errorf("source lookup: %w", err)
	}
	if q.Offset >= len(data) {
		return page{}, nil
	}
	data = data[q.Offset:]
	const limit = 8192
	if len(data) <= limit {
		return page{Text: string(data)}, nil
	}
	end := limit
	for end > limit-utf8.UTFMax && !utf8.RuneStart(data[end]) {
		end--
	}
	return page{Text: string(data[:end]), Next: q.Offset + end}, nil
}

type citation struct {
	Path  string `json:"path"`
	Quote string `json:"quote"`
}

type sources struct {
	Attribution string     `json:"attribution"`
	Comparison  string     `json:"comparison"`
	Base        []citation `json:"base"`
	Head        []citation `json:"head"`
}

func (s snapshot) verify(src *sources) error {
	if src == nil {
		return errors.New("missing source comparison")
	}
	for name, refs := range map[string][]citation{"base": src.Base, "head": src.Head} {
		for _, ref := range refs {
			blob, err := s.file(s.revs[name], ref.Path)
			if err != nil || strings.TrimSpace(ref.Quote) == "" || !bytes.Contains(blob, []byte(ref.Quote)) {
				return fmt.Errorf("unverifiable %s citation in %q", name, ref.Path)
			}
		}
	}
	return nil
}
