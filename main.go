package main

import (
    "fmt"
    "time"

    "github.com/shirou/gopsutil/v3/cpu"
    "github.com/shirou/gopsutil/v3/mem"
)

func main() {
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

		// Convert bytes to MB
		totalMemoryMB := float64(memStat.Total) / 1024 / 1024
		usedMemoryMB := float64(memStat.Used) / 1024 / 1024

		// Print metrics
		fmt.Printf("CPU Usage: %.2f%%\n", cpuPercent[0])
		fmt.Printf("Memory Usage: %.2f%%\n", memStat.UsedPercent)
		fmt.Printf("Total Memory: %.2f MB\n", totalMemoryMB)
		fmt.Printf("Used Memory : %.2f MB\n", usedMemoryMB)
		fmt.Printf("Timestamp   : %s\n", time.Now().Format("2006-01-02 15:04:05"))
	}
}