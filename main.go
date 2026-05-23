package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	// Clean URL routes for sub-pages (must be registered before the catch-all)
	mux.HandleFunc("/sagrada", serveFile("public/sagrada.html"))
	mux.HandleFunc("/campnou", serveFile("public/campnou.html"))
	mux.HandleFunc("/ub", serveFile("public/ub.html"))

	// Serve all static files (CSS, images, index.html) from the public directory
	mux.Handle("/", http.FileServer(http.Dir("public")))

	log.Println("Barcelona Luxe server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}

func serveFile(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.URL.Path != r.URL.RawPath && r.URL.RawPath != "" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, path)
	}
}
