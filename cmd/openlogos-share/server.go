package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/openlogos-local/openlogos/internal/share"
)

//go:embed web/viewer.html web/style.css web/board.js
var webFiles embed.FS

var viewer = template.Must(template.New("viewer.html").Funcs(template.FuncMap{
	"number":   func(i int) int { return i + 1 },
	"emphasis": emphasis,
}).ParseFS(webFiles, "web/viewer.html"))

type textPart struct {
	Text   string
	Strong bool
}

func emphasis(value string) []textPart {
	var parts []textPart
	for {
		before, rest, opening := strings.Cut(value, "**")
		bold, after, closing := strings.Cut(rest, "**")
		if !opening || !closing {
			return append(parts, textPart{Text: value})
		}
		if strings.TrimSpace(bold) == "" {
			parts = append(parts, textPart{Text: before + "**" + bold + "**"})
		} else {
			parts = append(parts, textPart{Text: before}, textPart{Text: bold, Strong: true})
		}
		value = after
	}
}

type shareServer struct {
	publicURL string
	tokenHash [sha256.Size]byte
	dataDir   string
}

func newShareServer(publicURL, token, dataDir string) (http.Handler, error) {
	base, err := url.Parse(publicURL)
	if err != nil || base.Hostname() == "" || base.User != nil || base.Opaque != "" ||
		base.Path != "" && base.Path != "/" || base.RawQuery != "" || base.ForceQuery || base.Fragment != "" {
		return nil, errors.New("Informe uma origem pública válida em OPENLOGOS_SHARE_URL ou -public-url.")
	}
	if base.Scheme != "https" && !(base.Scheme == "http" &&
		(strings.EqualFold(base.Hostname(), "localhost") || net.ParseIP(base.Hostname()).IsLoopback())) {
		return nil, errors.New("A origem pública exige HTTPS. HTTP está disponível apenas para testes locais.")
	}
	if token == "" || strings.ContainsAny(token, " \t\r\n") {
		return nil, errors.New("Defina OPENLOGOS_SHARE_TOKEN com um token sem espaços.")
	}
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, err
	}
	s := shareServer{
		publicURL: strings.TrimSuffix(base.String(), "/"),
		tokenHash: sha256.Sum256([]byte(token)),
		dataDir:   dataDir,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/shares", s.create)
	mux.HandleFunc("GET /s/{id}", s.view)
	mux.HandleFunc("GET /openlogos/style.css", serveAsset("web/style.css", "text/css; charset=utf-8"))
	mux.HandleFunc("GET /openlogos/board.js", serveAsset("web/board.js", "text/javascript; charset=utf-8"))
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	return mux, nil
}

func serveAsset(file, mimeType string) http.HandlerFunc {
	data, err := webFiles.ReadFile(file)
	if err != nil {
		panic(err)
	}
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", mimeType)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		_, _ = w.Write(data)
	}
}

func (s shareServer) create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	hash := sha256.Sum256([]byte(token))
	if !ok || subtle.ConstantTimeCompare(s.tokenHash[:], hash[:]) != 1 {
		w.Header().Set("WWW-Authenticate", "Bearer")
		http.Error(w, "Publicação não autorizada.", http.StatusUnauthorized)
		return
	}
	if media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || media != "application/json" {
		http.Error(w, "Envie os dados em JSON.", http.StatusUnsupportedMediaType)
		return
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, share.MaxSnapshotBytes))
	var limit *http.MaxBytesError
	if errors.As(err, &limit) {
		http.Error(w, "Compartilhamento excede o tamanho permitido.", http.StatusRequestEntityTooLarge)
		return
	}
	if err != nil {
		http.Error(w, "Não foi possível ler o conteúdo.", http.StatusBadRequest)
		return
	}
	var snapshot share.Snapshot
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&snapshot); err != nil || decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "Conteúdo do compartilhamento inválido.", http.StatusBadRequest)
		return
	}
	if err := snapshot.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	data, err := json.Marshal(snapshot)
	if err != nil {
		http.Error(w, "Não foi possível preparar o compartilhamento.", http.StatusBadRequest)
		return
	}
	id, err := s.save(data)
	if err != nil {
		http.Error(w, "Não foi possível salvar o compartilhamento.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(struct {
		URL string `json:"url"`
	}{URL: s.publicURL + "/s/" + id})
}

func (s shareServer) save(data []byte) (string, error) {
	var randomID [16]byte
	rand.Read(randomID[:])
	id := hex.EncodeToString(randomID[:])
	file, err := os.CreateTemp(s.dataDir, ".pending-")
	if err != nil {
		return "", err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.Write(data)
	err = errors.Join(writeErr, file.Sync(), file.Close())
	if err != nil {
		return "", err
	}
	if err := os.Rename(file.Name(), filepath.Join(s.dataDir, id+".json")); err != nil {
		return "", err
	}
	return id, nil
}

func (s shareServer) view(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'self'; script-src 'self'; frame-ancestors 'none'; form-action 'none'; base-uri 'none'")
	id := r.PathValue("id")
	if len(id) != 32 || id != strings.ToLower(id) {
		http.NotFound(w, r)
		return
	}
	if _, err := hex.DecodeString(id); err != nil {
		http.NotFound(w, r)
		return
	}

	data, err := os.ReadFile(filepath.Join(s.dataDir, id+".json"))
	if errors.Is(err, os.ErrNotExist) {
		http.NotFound(w, r)
		return
	}
	var snapshot share.Snapshot
	if err != nil || json.Unmarshal(data, &snapshot) != nil || snapshot.Validate() != nil {
		http.Error(w, "Não foi possível abrir o compartilhamento.", http.StatusInternalServerError)
		return
	}
	var body bytes.Buffer
	if err := viewer.Execute(&body, snapshot); err != nil {
		http.Error(w, "Não foi possível mostrar o compartilhamento.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(body.Bytes())
}
