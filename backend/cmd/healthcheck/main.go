package main

import (
	"flag"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func main() {
	worker := flag.Bool("worker", false, "Check worker heartbeat")
	flag.Parse()
	if *worker {
		dir := os.Getenv("MEDIA_DIR")
		if dir == "" {
			dir = ".local/media"
		}
		info, err := os.Stat(filepath.Join(dir, ".worker-heartbeat"))
		if err != nil || time.Since(info.ModTime()) > 90*time.Second {
			os.Exit(1)
		}
		return
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	client := http.Client{Timeout: 3 * time.Second}
	r, err := client.Get("http://127.0.0.1:" + port + "/health/ready")
	if err != nil {
		os.Exit(1)
	}
	r.Body.Close()
	if r.StatusCode != 200 {
		os.Exit(1)
	}
}
