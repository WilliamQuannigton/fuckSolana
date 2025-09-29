package main

import (
	"fmt"
	"time"

	"solana-go-assignment/examples"
)

func main() {
	fmt.Println("🚀 Running Solana Event Monitoring Demo")
	fmt.Println("======================================")
	fmt.Println()

	// Run the event monitoring demo
	examples.RunSimpleEventDemo()

	fmt.Println("\n⏰ Demo completed. Press Ctrl+C to exit or wait 10 seconds...")
	time.Sleep(10 * time.Second)
}
