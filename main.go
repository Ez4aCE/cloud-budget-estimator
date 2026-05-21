package main

import (
	"fmt"
	"strconv"
)

func main() {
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
		fmt.Println("Invalid input! Enter numbers only")
	}
}
