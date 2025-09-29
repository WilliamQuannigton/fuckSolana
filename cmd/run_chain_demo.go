package main

import (
	"fmt"
	"time"

	"solana-go-assignment/examples"
)

func main() {
	fmt.Println("🚀 Running Solana Chain Interaction Demo")
	fmt.Println("=======================================")
	fmt.Println()

	// Run the chain interaction demo
	examples.RunChainInteractionDemo()

	fmt.Println("\n⏰ Demo completed. Press Ctrl+C to exit or wait 10 seconds...")
	time.Sleep(10 * time.Second)
}
