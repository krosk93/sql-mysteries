package main

import (
	"compress/gzip"
	"encoding/binary"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const rootDir = "/www"

func acceptsGzip(r *http.Request) bool {
	ae := r.Header.Get("Accept-Encoding")
	if !strings.Contains(ae, "gzip") {
		return false
	}
	for _, part := range strings.Split(ae, ",") {
		fields := strings.Split(strings.TrimSpace(part), ";")
		if strings.TrimSpace(fields[0]) != "gzip" {
			continue
		}
		for _, param := range fields[1:] {
			param = strings.TrimSpace(param)
			if strings.HasPrefix(param, "q=") {
				q := strings.TrimLeft(strings.TrimPrefix(param, "q="), "0.")
				if q == "" {
					return false
				}
			}
		}
		return true
	}
	return false
}

func setContentType(w http.ResponseWriter, name string) {
	ext := filepath.Ext(name)
	ctype := mime.TypeByExtension(ext)
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ctype)
}

func serveGzipFile(w http.ResponseWriter, r *http.Request, f *os.File, name string, st os.FileInfo) {
	w.Header().Set("Vary", "Accept-Encoding")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	setContentType(w, name)

	if acceptsGzip(r) {
		w.Header().Set("Content-Encoding", "gzip")
		w.Header().Set("Content-Length", strconv.FormatInt(st.Size(), 10))
		http.ServeContent(w, r, name, st.ModTime(), f)
		return
	}

	// Client does not accept gzip: stream the decompressed file.
	size, err := uncompressedSize(f)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	gz, err := gzip.NewReader(f)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	defer gz.Close()

	w.Header().Set("Content-Length", strconv.FormatUint(uint64(size), 10))
	http.ServeContent(w, r, name, st.ModTime(), &gzipReadSeeker{f: f, gz: gz, size: int64(size)})
}

// gzipReadSeeker adapts a gzip stream so http.ServeContent can handle HEAD and ranges.
type gzipReadSeeker struct {
	f    *os.File
	gz   *gzip.Reader
	size int64
	pos  int64
}

func (g *gzipReadSeeker) Read(p []byte) (int, error) {
	n, err := g.gz.Read(p)
	g.pos += int64(n)
	return n, err
}

func (g *gzipReadSeeker) Seek(offset int64, whence int) (int64, error) {
	var target int64
	switch whence {
	case io.SeekStart:
		target = offset
	case io.SeekCurrent:
		target = g.pos + offset
	case io.SeekEnd:
		target = g.size + offset
	default:
		return 0, os.ErrInvalid
	}
	if target < 0 {
		return 0, os.ErrInvalid
	}
	if _, err := g.f.Seek(0, io.SeekStart); err != nil {
		return 0, err
	}
	if err := g.gz.Reset(g.f); err != nil {
		return 0, err
	}
	g.pos = 0
	if target > 0 {
		if _, err := io.CopyN(io.Discard, g.gz, target); err != nil {
			return 0, err
		}
		g.pos = target
	}
	return target, nil
}

func uncompressedSize(f *os.File) (uint32, error) {
	st, err := f.Stat()
	if err != nil {
		return 0, err
	}
	if st.Size() < 4 {
		return 0, io.ErrUnexpectedEOF
	}
	var buf [4]byte
	if _, err := f.ReadAt(buf[:], st.Size()-4); err != nil {
		return 0, err
	}
	return binary.LittleEndian.Uint32(buf[:]), nil
}

func handle(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	upath := r.URL.Path
	if upath == "" || upath == "/" {
		upath = "/index.html"
	}
	clean := path.Clean("/" + upath)
	rel := strings.TrimPrefix(clean, "/")
	if rel == "" || strings.HasPrefix(rel, "..") {
		http.NotFound(w, r)
		return
	}

	full := filepath.Join(rootDir, filepath.FromSlash(rel))
	if !strings.HasPrefix(full, rootDir+string(os.PathSeparator)) {
		http.NotFound(w, r)
		return
	}

	// Prefer a pre-compressed .gz file when available.
	if f, err := os.Open(full + ".gz"); err == nil {
		st, err := f.Stat()
		if err != nil {
			f.Close()
			http.NotFound(w, r)
			return
		}
		defer f.Close()
		serveGzipFile(w, r, f, rel, st)
		return
	}

	// Uncompressed asset (images).
	f, err := os.Open(full)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	setContentType(w, rel)
	http.ServeContent(w, r, rel, st.ModTime(), f)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("Listening on %s", addr)
	srv := &http.Server{
		Addr:              addr,
		Handler:           http.HandlerFunc(handle),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Fatal(srv.ListenAndServe())
}
