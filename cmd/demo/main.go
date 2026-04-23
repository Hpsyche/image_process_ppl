package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/hpsyche/image-process-ppl/frontend"
	pplvips "github.com/hpsyche/image-process-ppl/ppl"
)

const (
	defaultAddr         = ":8080"
	maxUploadSize int64 = 32 << 20
	maxFormMemory int64 = 64 << 20
)

func main() {
	logger := log.New(os.Stdout, "[demo] ", log.LstdFlags)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/healthz", handleHealth)
	mux.HandleFunc("/api/process", handleProcess)
	staticHandler := http.FileServer(http.FS(frontend.StaticFS()))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/atelier.html", http.StatusFound)
			return
		}
		staticHandler.ServeHTTP(w, r)
	})

	addr := envOrDefault("PORT", defaultAddr)
	if !strings.Contains(addr, ":") {
		addr = ":" + addr
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           loggingMiddleware(logger, mux),
		ReadHeaderTimeout: 10 * time.Second,
	}

	logger.Printf("image demo listening on http://localhost%s", addr)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Fatal(err)
	}
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

func handleProcess(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(maxFormMemory); err != nil {
		http.Error(w, fmt.Sprintf("parse multipart form: %v", err), http.StatusBadRequest)
		return
	}

	req, err := decodeProcessRequest(r.FormValue("request"))
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	imageData, _, err := readMultipartFile(r, "image")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	cleanupFns := make([]func(), 0, 2)
	defer func() {
		for _, cleanup := range cleanupFns {
			cleanup()
		}
	}()

	processInfo, err := req.toProcessInfo(func(fieldName, urlValue string) (string, error) {
		path, cleanup, err := resolveWatermarkSource(r, fieldName, urlValue)
		if err != nil {
			return "", err
		}
		if cleanup != nil {
			cleanupFns = append(cleanupFns, cleanup)
		}
		return path, nil
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	processor := pplvips.NewProcessor()
	meta, err := processor.Metadata(imageData)
	if err != nil {
		http.Error(w, fmt.Sprintf("read image metadata: %v", err), http.StatusBadRequest)
		return
	}

	meta.Data = imageData
	result, err := processor.Process(meta, processInfo)
	if err != nil {
		http.Error(w, fmt.Sprintf("process image: %v", err), http.StatusInternalServerError)
		return
	}

	format := imageTypeName(result.Metadata.Format)
	filename := "processed"
	if format != "" {
		filename += "." + format
	}

	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", mimeTypeForImage(result.Metadata.Format))
	w.Header().Set("Content-Disposition", fmt.Sprintf("inline; filename=%q", filename))
	w.Header().Set("X-Image-Width", strconv.Itoa(result.Metadata.Width))
	w.Header().Set("X-Image-Height", strconv.Itoa(result.Metadata.Height))
	w.Header().Set("X-Image-Size", strconv.Itoa(result.Metadata.Size))
	w.Header().Set("X-Image-Format", format)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(result.Data)
}

func decodeProcessRequest(raw string) (*processRequest, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("missing request payload")
	}

	var req processRequest
	if err := json.Unmarshal([]byte(raw), &req); err != nil {
		return nil, fmt.Errorf("decode request json: %w", err)
	}
	return &req, nil
}

func readMultipartFile(r *http.Request, field string) ([]byte, string, error) {
	file, header, err := r.FormFile(field)
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			return nil, "", fmt.Errorf("missing %s file", field)
		}
		return nil, "", fmt.Errorf("read %s file: %w", field, err)
	}
	defer file.Close()

	limited := io.LimitReader(file, maxUploadSize+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, "", fmt.Errorf("read %s file: %w", field, err)
	}
	if int64(len(data)) > maxUploadSize {
		return nil, "", fmt.Errorf("%s exceeds %d MB", field, maxUploadSize>>20)
	}

	return data, header.Filename, nil
}

func resolveWatermarkSource(r *http.Request, field, urlValue string) (string, func(), error) {
	if strings.TrimSpace(urlValue) != "" {
		return strings.TrimSpace(urlValue), nil, nil
	}

	file, header, err := r.FormFile(field)
	if err != nil {
		if errors.Is(err, http.ErrMissingFile) {
			return "", nil, nil
		}
		return "", nil, fmt.Errorf("read %s: %w", field, err)
	}
	defer file.Close()

	ext := filepath.Ext(header.Filename)
	tmpFile, err := os.CreateTemp("", field+"-*"+ext)
	if err != nil {
		return "", nil, fmt.Errorf("create temp file for %s: %w", field, err)
	}

	cleanup := func() {
		_ = os.Remove(tmpFile.Name())
	}

	written, err := io.Copy(tmpFile, io.LimitReader(file, maxUploadSize+1))
	if closeErr := tmpFile.Close(); closeErr != nil && err == nil {
		err = closeErr
	}
	if err != nil {
		cleanup()
		return "", nil, fmt.Errorf("write temp file for %s: %w", field, err)
	}
	if written > maxUploadSize {
		cleanup()
		return "", nil, fmt.Errorf("%s exceeds %d MB", field, maxUploadSize>>20)
	}

	return tmpFile.Name(), cleanup, nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func loggingMiddleware(logger *log.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}
