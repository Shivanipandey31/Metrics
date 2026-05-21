package main

import (
	"encoding/json"
    "fmt"
    "time"
	"net/http"
	"database/sql"
    _ "github.com/lib/pq"
	"sync" //concurrency safe access to shared resources
    "github.com/shirou/gopsutil/v3/cpu"
    "github.com/shirou/gopsutil/v3/mem"
	"github.com/rs/cors"
	"os"
)

type Metrics struct {
	CPU       float64 `json:"cpu"`
	Memory    float64 `json:"memory"`
	Timestamp string  `json:"timestamp"`
}

var currentMetrics Metrics //Global variable to store the latest metrics

var mu sync.RWMutex //Mutex to protect access to currentMetrics
var db *sql.DB // Global database connection variable

func main() {

	connectDB() // Connect to the database(postgreSQL)

	//start background goroutine to collect metrics
	go collectMetrics() 

	http.HandleFunc("/metrics" , metricsHandler) // register HTTP handler for /metrics endpoint
	http.HandleFunc("/history", historyHandler) // register HTTP handler for /history endpoint
	//start HTTP server on port 8080
	c := cors.New(cors.Options{
	AllowedOrigins: []string{"http://localhost:3000"},
	AllowCredentials: true,
	})

		handler := c.Handler(http.DefaultServeMux)

	port := os.Getenv("PORT")

if port == "" {
	port = "8080"
}

fmt.Println("Starting server on port:", port)

err := http.ListenAndServe(":"+port, handler)

if err != nil {
	fmt.Println("Error starting server:", err)
}
}

func connectDB() {
	dbHost := os.Getenv("DB_HOST")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PASSWORD")
	dbName := os.Getenv("DB_NAME")
	dbPort := os.Getenv("DB_PORT")

	connStr := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=require",
	    dbHost,
	    dbUser,
	    dbPassword,
	    dbName,
	    dbPort,
)
	var err error

	// Open database connection
	db,err=sql.Open("postgres", connStr)
	if err!=nil{
		fmt.Println("Error connecting to database:", err)
		return
	}

	err=db.Ping() // Check if the connection is alive
	if err != nil {
		fmt.Println("Database connection failed:", err)
		return
	}
	fmt.Println("Connected to PostgreSQL!")
}

//Background function to collect CPU and memory metrics every 5 seconds
func collectMetrics() {
// Create a ticker that sends a signal every 5 seconds
    ticker := time.NewTicker(5 * time.Second) //A ticker sends signals repeatedly at fixed intervals.
    defer ticker.Stop() //Stop the ticker when the function returns.

    fmt.Println("Starting system monitoring...")
    // Infinite loop to continuously monitor system metrics
    for {
        //wait until ticker sends a signal, then call the function to get and print CPU and memory usage.
        <-ticker.C
	// Get overall CPU usage over a 1-second interval
		cpuPercent, err := cpu.Percent(time.Second, false)
		if err != nil {
			fmt.Println("Error getting CPU usage:", err)
			continue
		}

		// Get virtual memory statistics
		memStat, err := mem.VirtualMemory()
		if err != nil {
			fmt.Println("Error getting memory usage:", err)
			continue
		}

		mu.Lock() //Lock the mutex before updating currentMetrics
		currentMetrics = Metrics{
			CPU: cpuPercent[0],
			Memory: memStat.UsedPercent,
			Timestamp: time.Now().Format("2006-01-02 15:04:05"),
		}

		mu.Unlock() //Unlock the mutex after updating currentMetrics

		// Insert metrics into PostgreSQL
		_, err = db.Exec(
			"INSERT INTO metrics(cpu, memory, timestamp) VALUES($1, $2, $3)",
			currentMetrics.CPU,
			currentMetrics.Memory,
			currentMetrics.Timestamp,
		)

		if err != nil {
			fmt.Println("Error inserting metrics:", err)
			continue
		}  
		fmt.Println("Metrics updated")
	}
}

//API handler for /metrics endpoint
func metricsHandler(w http.ResponseWriter, r *http.Request) {
	mu.RLock() //Lock the mutex for reading currentMetrics
	defer mu.RUnlock() //Unlock the mutex after reading currentMetrics

	w.Header().Set("Content-Type", "application/json") //Set response content type to JSON

	json.NewEncoder(w).Encode(currentMetrics) //Encode currentMetrics as JSON and write to response(struct -> JSON)
}

//API handler for /history endpoint
func historyHandler(w http.ResponseWriter, r *http.Request) {

	//SQL QUERY
	rows, err := db.Query("SELECT cpu, memory, timestamp FROM metrics ORDER BY id DESC LIMIT 20")
	if err != nil {
		http.Error(w, "Error fetching metrics history", http.StatusInternalServerError)
		return
	}
	//Ensure that the rows are closed after processing to free up database resources
	defer rows.Close()

	var metricsHistory []Metrics
	for rows.Next() {
		var metric Metrics
		var timestamp time.Time

		// Read row values into variables
		err := rows.Scan(
			&metric.CPU,
			&metric.Memory,
			&timestamp,
		)

		if err !=nil {
			http.Error(w, "Error scanning rows", http.StatusInternalServerError)
			return
		}

		metric.Timestamp =timestamp.Format("2006-01-02 15:04:05") 

		// Add metric to slice
		metricsHistory = append(metricsHistory, metric)
	}

	// Set JSON header
	w.Header().Set("Content-Type", "application/json")

	// Return JSON response
	json.NewEncoder(w).Encode(metricsHistory)

}