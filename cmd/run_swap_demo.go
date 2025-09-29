package main

import (
	"fmt"
	"time"

	"solana-go-assignment/examples"
)

func main() {
	fmt.Println("🚀 Running Solana Token Swap Demo")
	fmt.Println("=================================")
	fmt.Println()

	// Run the token swap demo
	examples.RunSimpleSwapDemo()

	fmt.Println("\n⏰ Demo completed. Press Ctrl+C to exit or wait 10 seconds...")
	time.Sleep(10 * time.Second)
}
