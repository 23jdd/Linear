//go:build !js

// Package resources exposes explicitly selected native resources over the
// authenticated loopback server. Resource URLs work directly in Linear widgets.
package resources

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const Path = "/__linear/resource/"

type Resource struct{ ID, URL, Name, MIME string }
type entry struct {
	resource Resource
	open     func() (io.ReadSeeker, io.Closer, time.Time, error)
	stream   io.Reader
	closer   io.Closer
	used     bool
	upload   func(io.Reader) error
	limit    int64
}

type Store struct {
	mu      sync.Mutex
	entries map[string]*entry
	closed  bool
}

func New() *Store { return &Store{entries: make(map[string]*entry)} }

func (s *Store) add(name string, e *entry) (Resource, error) {
	name = path.Base(strings.ReplaceAll(name, "\\", "/"))
	if name == "." || name == "/" || name == "" {
		return Resource{}, fmt.Errorf("linear: resource must have a name")
	}
	var token [24]byte
	if _, err := rand.Read(token[:]); err != nil {
		return Resource{}, err
	}
	id := hex.EncodeToString(token[:])
	e.resource = Resource{ID: id, URL: Path + id + "/" + url.PathEscape(name), Name: name, MIME: mime.TypeByExtension(filepath.Ext(name))}
	// The path includes only an opaque identifier; no native file path is exposed.
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Resource{}, fmt.Errorf("linear: resource store closed")
	}
	s.entries[id] = e
	return e.resource, nil
}

// Expose registers a single regular file. It never exposes a whole directory.
func (s *Store) Expose(file string) (Resource, error) {
	abs, err := filepath.Abs(file)
	if err != nil {
		return Resource{}, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return Resource{}, err
	}
	if !info.Mode().IsRegular() {
		return Resource{}, fmt.Errorf("linear: not a regular file")
	}
	return s.add(info.Name(), &entry{open: func() (io.ReadSeeker, io.Closer, time.Time, error) {
		f, err := os.Open(abs)
		if err != nil {
			return nil, nil, time.Time{}, err
		}
		stat, err := f.Stat()
		if err != nil || !stat.Mode().IsRegular() {
			_ = f.Close()
			return nil, nil, time.Time{}, fmt.Errorf("linear: resource unavailable")
		}
		return f, f, stat.ModTime(), nil
	}})
}

// Bytes takes a snapshot of the supplied bytes.
func (s *Store) Bytes(name string, data []byte) (Resource, error) {
	copyData := bytes.Clone(data)
	return s.add(name, &entry{open: func() (io.ReadSeeker, io.Closer, time.Time, error) {
		return bytes.NewReader(copyData), nil, time.Time{}, nil
	}})
}

// Embed registers a file from an arbitrary fs.FS, including embed.FS.
func (s *Store) Embed(files fs.FS, filename string) (Resource, error) {
	if files == nil || !fs.ValidPath(filename) {
		return Resource{}, fmt.Errorf("linear: invalid embedded resource path")
	}
	info, err := fs.Stat(files, filename)
	if err != nil {
		return Resource{}, err
	}
	if !info.Mode().IsRegular() {
		return Resource{}, fmt.Errorf("linear: not a regular file")
	}
	return s.add(info.Name(), &entry{open: func() (io.ReadSeeker, io.Closer, time.Time, error) {
		f, err := files.Open(filename)
		if err != nil {
			return nil, nil, time.Time{}, err
		}
		if reader, ok := f.(io.ReadSeeker); ok {
			return reader, f, info.ModTime(), nil
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		return bytes.NewReader(data), nil, info.ModTime(), err
	}})
}

// Stream registers a one-shot reader. Non-seekable streams do not support Range.
// A reader implementing io.Closer is closed after consumption or release.
func (s *Store) Stream(name string, reader io.Reader) (Resource, error) {
	if reader == nil {
		return Resource{}, fmt.Errorf("linear: nil stream")
	}
	closer, _ := reader.(io.Closer)
	return s.add(name, &entry{stream: reader, closer: closer})
}

// AcceptUpload creates a one-use, size-limited POST URL. The callback consumes
// the uploaded bytes directly without serializing them through RPC.
func (s *Store) AcceptUpload(name string, maxBytes int64, receive func(io.Reader) error) (Resource, error) {
	if maxBytes <= 0 || receive == nil {
		return Resource{}, fmt.Errorf("linear: invalid upload policy")
	}
	return s.add(name, &entry{upload: receive, limit: maxBytes})
}

func (s *Store) Release(id string) {
	s.mu.Lock()
	e := s.entries[id]
	delete(s.entries, id)
	s.mu.Unlock()
	if e != nil && e.closer != nil {
		_ = e.closer.Close()
	}
}

func (s *Store) Close() {
	s.mu.Lock()
	entries := s.entries
	s.entries = make(map[string]*entry)
	s.closed = true
	s.mu.Unlock()
	for _, e := range entries {
		if e.closer != nil {
			_ = e.closer.Close()
		}
	}
}

func (s *Store) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	id, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, Path), "/")
	s.mu.Lock()
	e := s.entries[id]
	if e == nil {
		s.mu.Unlock()
		http.NotFound(w, r)
		return
	}
	if e.upload != nil {
		if r.Method != http.MethodPost {
			s.mu.Unlock()
			w.Header().Set("Allow", "POST")
			http.Error(w, "method not allowed", 405)
			return
		}
		if e.used {
			s.mu.Unlock()
			http.Error(w, "upload already used", 410)
			return
		}
		e.used = true
		s.mu.Unlock()
		if r.ContentLength > e.limit {
			http.Error(w, "upload too large", 413)
			return
		}
		body := http.MaxBytesReader(w, r.Body, e.limit)
		defer body.Close()
		if err := e.upload(body); err != nil {
			http.Error(w, "upload rejected", 400)
			return
		}
		if _, err := io.Copy(io.Discard, body); err != nil {
			http.Error(w, "upload too large or unreadable", 413)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		s.mu.Unlock()
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", 405)
		return
	}
	if e.stream != nil && (e.used || r.Header.Get("Range") != "") {
		used := e.used
		s.mu.Unlock()
		if used {
			http.Error(w, "stream already consumed", 410)
		} else {
			http.Error(w, "stream not seekable", 416)
		}
		return
	}
	if e.stream != nil && r.Method == http.MethodGet {
		e.used = true
	}
	s.mu.Unlock()
	w.Header().Set("Cache-Control", "no-store")
	// Exposed active documents must not gain the application's privileged origin.
	w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
	if e.resource.MIME != "" {
		w.Header().Set("Content-Type", e.resource.MIME)
	} else {
		w.Header().Set("Content-Type", "application/octet-stream")
	}
	if r.URL.Query().Get("download") == "1" {
		w.Header().Set("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": e.resource.Name}))
	}
	if e.open != nil {
		reader, closer, mod, err := e.open()
		if err != nil {
			http.NotFound(w, r)
			return
		}
		if closer != nil {
			defer closer.Close()
		}
		http.ServeContent(w, r, e.resource.Name, mod, reader)
		return
	}
	if r.Method == http.MethodHead {
		return
	}
	defer s.Release(id)
	_, _ = io.Copy(w, e.stream)
}
