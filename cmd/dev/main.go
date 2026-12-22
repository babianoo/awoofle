// Command dev runs Awoofle on your own computer, imitating Vercel:
// /api/... and /post/ go to the Go router, everything else is served as a
// file from the repo root (so / shows index.html).
//
// The page at /post/ is built into the program, so after changing
// pkg/pages/post.html, stop this and run it again.
//
// Run it from the repo root:
//
//	go run ./cmd/dev
//
// Don't rename this folder to cmd/server or cmd/api: Vercel treats those
// names as "run the whole program as one server", a different mode.
package main

import (
	"bufio"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/babianoo/awoofle/pkg/router"
)

func main() {
	loadEnvFile(".env.local")

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	mux := http.NewServeMux()
	mux.Handle("/api/", router.Mux())
	// The pages that Go fills in. vercel.json has the same list.
	mux.Handle("/post", router.Mux())
	mux.Handle("/post/", router.Mux())
	mux.Handle("/", hideDotFiles(http.FileServer(http.Dir("."))))

	// "localhost" means only this computer can open it, not others on the network.
	addr := "localhost:" + port
	log.Printf("Awoofle running at http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, logRequests(mux)))
}

// hideDotFiles refuses any path with a part starting with ".", such as
// .env.local or .git/config, so secrets are never served.
func hideDotFiles(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, part := range strings.Split(r.URL.Path, "/") {
			if strings.HasPrefix(part, ".") {
				http.NotFound(w, r)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// logRequests prints one line per request, like "GET /api/health".
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

// loadEnvFile reads KEY=VALUE lines from path into the environment, the way
// Vercel provides settings to the deployed app. Blank lines and lines
// starting with # are skipped, and settings already in the environment win.
// A missing file is fine: there may be nothing to load yet.
func loadEnvFile(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, value)
		}
	}
}
