package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"passwordgen/internal/generator"
)

const (
	defaultPort = "8070"
	minLength   = 1
	maxLength   = 128
)

type passwordRequest struct {
	Length    int  `json:"length"`
	Lowercase bool `json:"lowercase"`
	Uppercase bool `json:"uppercase"`
	Digits    bool `json:"digits"`
	Specials  bool `json:"specials"`
}

type passwordResponse struct {
	Password string `json:"password"`
	Length   int    `json:"length"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", healthHandler)
	mux.HandleFunc("GET /api/options", optionsHandler)
	mux.HandleFunc("GET /api/password", passwordGetHandler)
	mux.HandleFunc("POST /api/password", passwordPostHandler)
	mux.Handle("/", http.FileServer(http.Dir("web")))

	addr := ":" + defaultPort
	fmt.Printf("Password generator server: http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status":  "ok",
		"service": "password generator",
	})
}

func optionsHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"minLength": minLength,
		"maxLength": maxLength,
		"categories": map[string]string{
			"lowercase": "abcdefghijklmnopqrstuvwxyz",
			"uppercase": "ABCDEFGHIJKLMNOPQRSTUVWXYZ",
			"digits":    "0123456789",
			"specials":  "!@#$%^&*()-_=+[]{}<>?/|",
		},
	})
}

func passwordGetHandler(w http.ResponseWriter, r *http.Request) {
	length, err := strconv.Atoi(r.URL.Query().Get("length"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "length must be a number")
		return
	}

	req := passwordRequest{
		Length:    length,
		Lowercase: parseBoolQuery(r, "lowercase"),
		Uppercase: parseBoolQuery(r, "uppercase"),
		Digits:    parseBoolQuery(r, "digits"),
		Specials:  parseBoolQuery(r, "specials"),
	}

	generateAndWrite(w, req)
}

func passwordPostHandler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req passwordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "request body must be valid JSON")
		return
	}

	generateAndWrite(w, req)
}

func generateAndWrite(w http.ResponseWriter, req passwordRequest) {
	if err := validatePasswordRequest(req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	password, err := generator.Generate(req.Length, generator.Options{
		Lowercase: req.Lowercase,
		Uppercase: req.Uppercase,
		Digits:    req.Digits,
		Specials:  req.Specials,
	})
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, passwordResponse{
		Password: password,
		Length:   len([]rune(password)),
	})
}

func validatePasswordRequest(req passwordRequest) error {
	if req.Length < minLength || req.Length > maxLength {
		return fmt.Errorf("length must be between %d and %d", minLength, maxLength)
	}
	if !req.Lowercase && !req.Uppercase && !req.Digits && !req.Specials {
		return fmt.Errorf("select at least one character category")
	}

	return nil
}

func parseBoolQuery(r *http.Request, key string) bool {
	value := r.URL.Query().Get(key)
	result, err := strconv.ParseBool(value)
	return err == nil && result
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}
