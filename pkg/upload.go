package pkg

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// UploadDir is where uploaded files are stored (relative to the working dir).
const UploadDir = "uploads"

const maxUploadBytes = 20 << 20 // 20 MB

type UploadResponse struct {
	URI          string `json:"uri"`
	NomeOriginal string `json:"nome_original"`
	TipoMime     string `json:"tipo_mime"`
	TamanhoBytes int64  `json:"tamanho_bytes"`
}

// UploadFile accepts a multipart "file" field, stores it under UploadDir and
// returns its public URL plus metadata to create an Arquivo record.
func UploadFile(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		http.Error(w, "Arquivo muito grande ou inválido (máx. 20 MB)", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "Campo 'file' ausente", http.StatusBadRequest)
		return
	}
	defer file.Close()

	if err := os.MkdirAll(UploadDir, 0o755); err != nil {
		http.Error(w, "Erro ao preparar armazenamento", http.StatusInternalServerError)
		return
	}

	ext := filepath.Ext(header.Filename)
	base := sanitizeFilename(strings.TrimSuffix(header.Filename, ext))
	name := fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), base, ext)
	dstPath := filepath.Join(UploadDir, name)

	dst, err := os.Create(dstPath)
	if err != nil {
		http.Error(w, "Erro ao salvar arquivo", http.StatusInternalServerError)
		return
	}
	defer dst.Close()

	size, err := io.Copy(dst, file)
	if err != nil {
		http.Error(w, "Erro ao gravar arquivo", http.StatusInternalServerError)
		return
	}

	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	uri := fmt.Sprintf("%s://%s/uploads/%s", scheme, r.Host, name)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(UploadResponse{
		URI:          uri,
		NomeOriginal: header.Filename,
		TipoMime:     header.Header.Get("Content-Type"),
		TamanhoBytes: size,
	})
}

// sanitizeFilename keeps the original name readable while stripping anything
// that isn't alphanumeric, dash, underscore or dot.
func sanitizeFilename(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if out == "" {
		out = "file"
	}
	return out
}
