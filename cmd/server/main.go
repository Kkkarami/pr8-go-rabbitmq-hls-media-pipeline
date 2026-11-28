package main

import (
	"log"
	"net/http"
	"path/filepath"
	"strings"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/hls/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Range")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		filename := strings.TrimPrefix(r.URL.Path, "/hls/")
		ext := filepath.Ext(filename)

		switch ext {
		case ".m3u8":
			w.Header().Set("Content-Type", "application/vnd.apple.mpegurl")
			w.Header().Set("Cache-Control", "no-cache")
		case ".ts":
			w.Header().Set("Content-Type", "video/mp2t")
		default:
			http.Error(w, "Unsupported file type", http.StatusUnsupportedMediaType)
			return
		}

		http.StripPrefix("/hls/", http.FileServer(http.Dir("./hls"))).ServeHTTP(w, r)
	})

	log.Println("HLS HTTP Server запущено на порту 8080")

	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal("Помилка HTTP-сервера:", err)
	}
}