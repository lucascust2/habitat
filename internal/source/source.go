// Package source verifies and retrieves the pinned public inputs.
package source

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/lucascust2/real-estate-speculation/internal/jsonfmt"
	"github.com/lucascust2/real-estate-speculation/internal/tabular"
)

var (
	unordered = regexp.MustCompile(`^(?:ny(?:20\d{2}|-blocks)|(?:chi|phl|dc|det|mke|mpls|atl)-[a-z0-9-]+)\.csv$`)
	bls       = regexp.MustCompile(`^c(19|20)\d{2}\.json$`)
)

func SHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Digest is SHA256 except where a publisher returns the same data in varying bytes.
func Digest(path string) (string, error) {
	name := filepath.Base(path)
	var data []byte
	switch {
	case unordered.MatchString(name):
		// Live APIs can reorder the same records. Preserve duplicates and quoted newlines.
		f, err := os.Open(path)
		if err != nil {
			return "", err
		}
		defer f.Close()
		var rows [][]string
		for row, err := range tabular.CSV(f, ',') {
			if err != nil {
				return "", err
			}
			rows = append(rows, append([]string{}, row...))
		}
		if len(rows) == 0 {
			return "", errors.New("empty source: " + name)
		}
		slices.SortFunc(rows[1:], slices.Compare[[]string])
		if data, err = jsonfmt.Marshal(rows, jsonfmt.CompactASCII); err != nil {
			return "", err
		}
	case bls.MatchString(name):
		// BLS includes the server's elapsed milliseconds even for identical observations.
		raw, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		value, err := jsonfmt.Unmarshal(raw)
		if err != nil {
			return "", err
		}
		response, ok := value.(*jsonfmt.Dict)
		if !ok {
			return "", errors.New("unexpected BLS response: " + name)
		}
		response.Delete("responseTime")
		format := jsonfmt.CompactASCII
		format.SortKeys = true
		if data, err = jsonfmt.Marshal(response, format); err != nil {
			return "", err
		}
	default:
		return SHA256(path)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

type Entry struct {
	Name, Digest, URL, Range string
}

func Manifest(path string) ([]Entry, error) {
	text, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if bytes.HasPrefix(bytes.TrimSpace(text), []byte("[")) {
		var rows [][]string
		if err := json.Unmarshal(text, &rows); err != nil {
			return nil, err
		}
		entries := make([]Entry, len(rows))
		for i, r := range rows {
			entries[i] = Entry{Name: r[0], Digest: r[1], URL: r[2]}
		}
		return entries, nil
	}
	var entries []Entry
	for line := range strings.Lines(string(text)) {
		f := strings.Fields(line)
		if len(f) < 2 {
			return nil, fmt.Errorf("bad manifest line in %s", path)
		}
		e := Entry{Name: f[0], Digest: f[1]}
		if len(f) > 2 {
			e.URL = f[2]
		}
		if len(f) > 3 {
			e.Range = strings.Join(f[3:], "-")
		}
		entries = append(entries, e)
	}
	return entries, nil
}

var client = &http.Client{
	Timeout: 15 * time.Minute,
	CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Scheme != "https" || len(via) > 20 {
			return errors.New("refusing redirect to " + r.URL.Scheme)
		}
		// Presigned storage links sign the host without the default port.
		r.URL.Host = strings.TrimSuffix(r.URL.Host, ":443")
		r.Host = ""
		return nil
	},
}

func Fetch(url, path, byteRange string) error {
	if !strings.HasPrefix(url, "https://") {
		return errors.New("only HTTPS sources are allowed: " + url)
	}
	if strings.Contains(url, "Server/") && strings.Contains(url, "/query?") && !strings.Contains(url, "f=geojson") {
		return arcgisCSV(url, path)
	}
	return retrieve(url, path, byteRange)
}

func retrieve(url, path, byteRange string) error {
	var err error
	for attempt := range 3 {
		if attempt > 0 {
			time.Sleep(time.Duration(attempt) * 2 * time.Second)
		}
		var retry bool
		if retry, err = fetch(url, path, byteRange); err == nil || !retry {
			return err
		}
	}
	return err
}

func fetch(url, path, byteRange string) (bool, error) {
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, err
	}
	request.Header.Set("User-Agent", "habitat-research (housing research)")
	if byteRange != "" {
		request.Header.Set("Range", "bytes="+byteRange)
	}
	response, err := client.Do(request)
	if err != nil {
		return true, err
	}
	defer response.Body.Close()
	want := http.StatusOK
	if byteRange != "" {
		want = http.StatusPartialContent
	}
	if response.StatusCode != want {
		retry := response.StatusCode == 408 || response.StatusCode == 429 || response.StatusCode >= 500
		return retry, fmt.Errorf("%s: %s", url, response.Status)
	}
	part, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".part*")
	if err != nil {
		return false, err
	}
	defer os.Remove(part.Name())
	_, err = io.Copy(part, response.Body)
	if closeErr := part.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return true, err
	}
	return false, os.Rename(part.Name(), path)
}

// SocrataURL builds a NYC Open Data query from name and value pairs.
func SocrataURL(dataset string, params ...string) string {
	var query []string
	for i := 0; i < len(params); i += 2 {
		query = append(query, url.QueryEscape("$"+params[i])+"="+url.QueryEscape(params[i+1]))
	}
	return "https://data.cityofnewyork.us/resource/" + dataset + ".csv?" + strings.Join(query, "&")
}

// Check describes the first listed file whose digest differs, limited to names when given.
func Check(directory string, entries []Entry, digest func(string) (string, error), names ...string) (string, error) {
	for _, e := range entries {
		if len(names) > 0 && !slices.Contains(names, e.Name) {
			continue
		}
		found, err := digest(filepath.Join(directory, e.Name))
		if err != nil {
			return "", err
		}
		if found != e.Digest {
			return e.Name + " (new digest " + found + ")", nil
		}
	}
	return "", nil
}

func Ensure(url, path string) error {
	if _, err := os.Stat(path); err == nil {
		return nil
	}
	return Fetch(url, path, "")
}

func Root() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return filepath.EvalSymlinks(dir)
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("run this command inside the repository")
		}
		dir = parent
	}
}

func Within(path, root string) bool {
	abs, err := filepath.Abs(path)
	if err != nil {
		return true
	}
	rest := ""
	for {
		if real, err := filepath.EvalSymlinks(abs); err == nil {
			abs = filepath.Join(real, rest)
			break
		}
		if filepath.Dir(abs) == abs {
			abs = filepath.Join(abs, rest)
			break
		}
		rest = filepath.Join(filepath.Base(abs), rest)
		abs = filepath.Dir(abs)
	}
	if real, err := filepath.EvalSymlinks(root); err == nil {
		root = real
	}
	relative, err := filepath.Rel(root, abs)
	return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
}

func Download(destination, manifest, root string) error {
	if Within(destination, root) {
		return errors.New("choose a temporary directory outside the repository")
	}
	entries, err := Manifest(manifest)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(destination, 0o755); err != nil {
		return err
	}
	for _, e := range entries {
		target := filepath.Join(destination, e.Name)
		if _, err := os.Stat(target); err == nil {
			return errors.New("file already exists: " + target)
		}
		if err := Fetch(e.URL, target, e.Range); err != nil {
			return err
		}
		digest, err := Digest(target)
		if err != nil {
			return err
		}
		if digest == e.Digest {
			fmt.Println(e.Name, "matched")
		} else {
			fmt.Println(e.Name, "source changed:", digest)
		}
	}
	return nil
}
