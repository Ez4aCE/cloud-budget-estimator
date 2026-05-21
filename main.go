package main

import (
	"fmt"
	"strconv"
)

func main() {
	for {
		var cpuCores string
		var ramGB string
		var storageGB string

		fmt.Println("Enter the number of CPU cores", cpuCores)
		fmt.Scanln(&cpuCores)

		fmt.Println("Enter the number of RAM GB", ramGB)
		fmt.Scanln(&ramGB)

		fmt.Println("Enter the number of Storage GB", storageGB)
		fmt.Scanln(&storageGB)

		cpu, err1 := strconv.Atoi(cpuCores)
		ram, err2 := strconv.Atoi(ramGB)
		storage, err3 := strconv.Atoi(storageGB)

		if err1 != nil || err2 != nil || err3 != nil {
			fmt.Println("❌ Invalid input! Enter numbers only")
			continue
		}
		if cpu <= 0 || ram <= 0 || storage <= 0 {
			fmt.Println("⚠️ Specs must be positive numbers only")
			continue
		}
		cpuCost := cpu * 500
		ramCost := ram * 200
		storageCost := storage * 50

		totalCost := cpuCost + ramCost + storageCost

		if totalCost > 5000 {
			fmt.Println("⚠️ Warning: Your configuration is expensive! ")
		}

		fmt.Printf("Monthly Cost Estimate : ₹%d\n", totalCost)

		var choice string
		fmt.Print("Do you want to calculate another configuration ? (y/n) : ")
		fmt.Scanln(&choice)

		if choice == "n" || choice == "no" {
			fmt.Println("Exiting...")
			break
		}
	}
}
