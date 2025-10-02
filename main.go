package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	mux := http.NewServeMux()

	// Serve static files (images, css, js)
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Serve the main redirect page
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		// Read and serve the HTML file
		htmlContent, err := os.ReadFile("index.html")
		if err != nil {
			http.Error(w, "Could not load page", http.StatusInternalServerError)
			log.Printf("Error reading index.html: %v", err)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(htmlContent)
	})

	link1 := "https://greaterjoke.com/y071kp60?key=b11183e175effe77a6686eb15ef01d8a"
	// Optional: Direct redirect endpoint
	mux.HandleFunc("/redirect", func(w http.ResponseWriter, r *http.Request) {
		targetURL := link1
		http.Redirect(w, r, targetURL, http.StatusTemporaryRedirect)
	})

	port := "8080"
	if envPort := os.Getenv("PORT"); envPort != "" {
		port = envPort
	}

	fmt.Printf("Server starting on port %s...\n", port)
	fmt.Printf("Visit: http://localhost:%s\n", port)

	log.Fatal(http.ListenAndServe(":"+port, mux))
}
