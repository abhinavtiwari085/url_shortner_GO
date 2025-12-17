package main

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type URL struct {
	Id        string    `json:"id"`
	LongURL   string    `json:"long_url"`
	ShortURL  string    `json:"short_url"`
	CreatedAt time.Time `json:"created_at"`
}

// map structure for storing URL data
var urlStore = make(map[string]URL)

func createShortURL(longURL string) string {
	shortURL := md5.New()
	shortURL.Write([]byte(longURL + time.Now().String()))
	shortURLStr := fmt.Sprintf("%x", shortURL.Sum(nil))[:8]

	url := URL{
		Id:        shortURLStr,
		LongURL:   longURL,
		ShortURL:  shortURLStr,
		CreatedAt: time.Now(),
	}
	urlStore[shortURLStr] = url

	return shortURLStr
}

func getLongURL(shortURL string) (string, bool) {
	if url, exists := urlStore[shortURL]; exists {
		return url.LongURL, true
	}
	return "", false
}

// JSON response structure
type Response struct {
	Message string `json:"message"`
	Data    URL    `json:"data,omitempty"`
}

func handler(w http.ResponseWriter, r *http.Request) {
	// CHANGED: parse form data once
	if err := r.ParseForm(); err != nil {
		http.Error(w, "Invalid form data", http.StatusBadRequest)
		return
	}

	// CHANGED: set JSON response header
	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodPost {
		longURL := r.FormValue("long_url")
		fmt.Println("Received long URL:", longURL)

		if longURL == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{
				Message: "long_url is required",
			})
			return
		}

		shortURL := createShortURL(longURL)

		response := Response{
			Message: "Short URL created successfully",
			Data:    urlStore[shortURL],
		}

		// CHANGED: encode JSON response
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(response)

	} else if r.Method == http.MethodGet {
		shortURL := r.URL.Query().Get("short_url")

		if shortURL == "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(Response{
				Message: "short_url is required",
			})
			return
		}

		if _, exists := getLongURL(shortURL); exists {
			response := Response{
				Message: "Long URL retrieved successfully",
				Data:    urlStore[shortURL],
			}

			// CHANGED: encode JSON response
			json.NewEncoder(w).Encode(response)
		} else {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(Response{
				Message: "Short URL not found",
			})
		}
	}
}

func main() {
	fmt.Println("Hello, World!")
	fmt.Println("server starting at port 3000")
	http.HandleFunc("/", handler)
	err := http.ListenAndServe(":3000", nil)
	if err != nil {
		fmt.Println("Error starting server:", err)
	}
}
