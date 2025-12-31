package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/gorilla/mux"
)

// Data structures
type DayStatus struct {
	Date   string `json:"date"`
	Status string `json:"status"` // red, amber, green
}

var (
	days  []DayStatus
	mutex sync.Mutex
)

func loadData(filePath string) {
	file, err := os.Open(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			days = []DayStatus{}
			return
		}
		log.Fatal(err)
	}
	defer file.Close()
	json.NewDecoder(file).Decode(&days)
}

func saveData(filePath string) {
	file, err := os.Create(filePath)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()
	json.NewEncoder(file).Encode(days)
}

// Handlers
func getDays(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	mutex.Lock()
	defer mutex.Unlock()
	json.NewEncoder(w).Encode(days)
}

func updateDay(w http.ResponseWriter, r *http.Request) {
	var newDay DayStatus
	if err := json.NewDecoder(r.Body).Decode(&newDay); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	mutex.Lock()
	defer mutex.Unlock()

	updated := false
	for i, d := range days {
		if d.Date == newDay.Date {
			days[i].Status = newDay.Status
			updated = true
			break
		}
	}
	if !updated {
		days = append(days, newDay)
	}
	saveData(os.Getenv("DATA_FILE"))
	w.WriteHeader(http.StatusOK)
}

func main() {
	dataFile := os.Getenv("DATA_FILE")
	if dataFile == "" {
		dataFile = "data.json"
	}

	loadData(dataFile)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r := mux.NewRouter()
	r.HandleFunc("/days", getDays).Methods("GET")
	r.HandleFunc("/days", updateDay).Methods("POST")

	// CORS middleware
	r.Use(mux.CORSMethodMiddleware(r))
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			next.ServeHTTP(w, r)
		})
	})

	srv := &http.Server{
		Handler:      r,
		Addr:         ":" + port,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	log.Println("Server running on port", port)
	log.Fatal(srv.ListenAndServe())
}
