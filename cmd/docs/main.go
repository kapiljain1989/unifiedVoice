package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("DOCS_PORT")
	if port == "" {
		port = "8090"
	}

	docsDir := os.Getenv("DOCS_DIR")
	if docsDir == "" {
		docsDir = "docs/api"
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, docsDir+"/swagger-ui.html")
	})

	mux.Handle("/docs/", http.StripPrefix("/docs/", http.FileServer(http.Dir(docsDir))))

	fmt.Printf("API docs available at http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
