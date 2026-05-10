package main

import (
	"encoding/json"
    "fmt"
    "time"
	"net/http"
	"sync" //concurrency safe access to shared resources
    "github.com/shirou/gopsutil/v3/cpu"
    "github.com/shirou/gopsutil/v3/mem"
)

type Metrics struct {
	CPU       float64 `json:"cpu"`
	Memory    float64 `json:"memory"`
	Timestamp string  `json:"timestamp"`
}

var currentMetrics Metrics //Global variable to store the latest metrics

var mu sync.RWMutex //Mutex to protect access to currentMetrics
func main() {
	//start background goroutine to collect metrics
	go collectMetrics() 

	http.HandleFunc("/metrics" , metricsHandler) // register HTTP handler for /metrics endpoint
	fmt.Println("Starting server on :8080...")
	//start HTTP server on port 8080
	err:= http.ListenAndServe(":8080", nil)
	if err!=nil{
		fmt.Println("Error starting server:", err)
	}
}

//Bac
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