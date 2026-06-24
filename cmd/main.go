package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"

	"nite/internal"
)

func main() {
	mux := http.NewServeMux()

	// Serve static files
	fs := http.FileServer(http.Dir("./web"))
	mux.Handle("/", fs)

	// API endpoint
	mux.HandleFunc("/api/classify", handleClassify)

	port := ":8080"
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║  NITE - News Intelligence Taxonomy Engine ║")
	fmt.Println("╚══════════════════════════════════════════╝")

	fmt.Printf("  Local loopback: http://localhost%s\n", port)
	fmt.Printf("  Wi-Fi Access:   http://%s%s\n\n", getLocalIP(), port)

	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// Helper function to dynamically grab your local network IP
func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "YOUR_IP"
	}
	for _, address := range addrs {
		if ipnet, ok := address.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return "YOUR_IP"
}

func handleClassify(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req internal.ClassifyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	rawURL := strings.TrimSpace(req.URL)
	if rawURL == "" {
		writeError(w, http.StatusBadRequest, "URL is required")
		return
	}

	log.Printf("[NITE] Classifying: %s", rawURL)

	// Step 1: Extract article
	article, err := internal.ExtractArticle(rawURL)
	if err != nil {
		log.Printf("[NITE] Extraction error: %v", err)
		w.WriteHeader(http.StatusUnprocessableEntity)
		json.NewEncoder(w).Encode(internal.APIResponse{Success: false, Error: err.Error()})
		return
	}
	log.Printf("[NITE] Extracted: %q (%d chars)", article.Title, len(article.Content))

	// Step 2: Classify
	result, err := internal.Classify(article)
	if err != nil {
		log.Printf("[NITE] Classification error: %v", err)
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	log.Printf("[NITE] Classified: genre=%s themes=%v", result.Genre, result.Themes)

	resp := internal.APIResponse{
		Success:        true,
		Classification: result,
		ArticleTitle:   article.Title,
	}

	json.NewEncoder(w).Encode(resp)
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(internal.APIResponse{
		Success: false,
		Error:   message,
	})
}
