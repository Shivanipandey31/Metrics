package main

import (
    "fmt"
    "time"

    "github.com/shirou/gopsutil/v3/cpu"
    "github.com/shirou/gopsutil/v3/mem"
)

func main() {
    // Get CPU usage (over 1 second interval)
    cpuPercent, err := cpu.Percent(time.Second, false)
    if err != nil {
        fmt.Println("Error getting CPU:", err)
        return
    }

    // Get memory usage
    memStat, err := mem.VirtualMemory()
    if err != nil {
        fmt.Println("Error getting memory:", err)
        return
    }

    // Print values
    fmt.Printf("CPU Usage: %.2f%%\n", cpuPercent[0])
    fmt.Printf("Memory Usage: %.2f%%\n", memStat.UsedPercent)
}