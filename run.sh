#!/bin/bash

# Solana-Go Assignment Runner Script

echo "🚀 Solana-Go Development Assignment"
echo "===================================="
echo ""

# Set environment variables
export SOLANA_NETWORK=devnet
export RPC_ENDPOINT=https://api.devnet.solana.com
export WS_ENDPOINT=wss://api.devnet.solana.com

echo "📋 Available Commands:"
echo "1. build    - Build the project"
echo "2. run      - Run the main application"
echo "3. demo     - Run individual demos"
echo "4. test     - Run tests"
echo "5. clean    - Clean build artifacts"
echo ""

case "$1" in
    "build")
        echo "🔨 Building project..."
        go build cmd/main.go
        if [ $? -eq 0 ]; then
            echo "✅ Build successful!"
        else
            echo "❌ Build failed!"
            exit 1
        fi
        ;;
    "run")
        echo "▶️  Running main application..."
        go run cmd/main.go
        ;;
    "demo")
        echo "🎯 Running demo examples..."
        echo "Choose a demo:"
        echo "1. Chain Interaction Demo"
        echo "2. Simple Event Monitoring Demo"
        echo "3. Simple Token Swap Demo"
        echo "4. All Demos (Sequential)"
        echo ""
        read -p "Enter demo number (1-4): " demo_choice
        
        case "$demo_choice" in
            "1")
                echo "Running Chain Interaction Demo..."
                go run cmd/run_chain_demo.go
                ;;
            "2")
                echo "Running Event Monitoring Demo..."
                go run cmd/run_event_demo.go
                ;;
            "3")
                echo "Running Token Swap Demo..."
                go run cmd/run_swap_demo.go
                ;;
            "4")
                echo "Running All Demos..."
                echo "1/3 Chain Interaction Demo:"
                go run cmd/run_chain_demo.go
                echo -e "\n2/3 Event Monitoring Demo:"
                go run cmd/run_event_demo.go
                echo -e "\n3/3 Token Swap Demo:"
                go run cmd/run_swap_demo.go
                ;;
            *)
                echo "Invalid demo choice. Please enter 1, 2, 3, or 4."
                exit 1
                ;;
        esac
        ;;
    "test")
        echo "🧪 Running tests..."
        go test ./pkg/...
        go test ./internal/...
        ;;
    "clean")
        echo "🧹 Cleaning build artifacts..."
        rm -f main
        go clean
        echo "✅ Clean complete!"
        ;;
    "help"|"")
        echo "Usage: ./run.sh [command]"
        echo ""
        echo "Examples:"
        echo "  ./run.sh build    # Build the project"
        echo "  ./run.sh run      # Run the main application"
        echo "  ./run.sh demo     # Run interactive demos"
        echo "  ./run.sh test     # Run tests"
        echo "  ./run.sh clean    # Clean build artifacts"
        echo ""
        echo "🌐 Network Configuration:"
        echo "  Default Network: $SOLANA_NETWORK"
        echo "  RPC Endpoint: $RPC_ENDPOINT"
        echo "  WebSocket Endpoint: $WS_ENDPOINT"
        echo ""
        echo "📚 Project Structure:"
        echo "  cmd/           - Application entry points"
        echo "  pkg/           - Core functionality packages"
        echo "  internal/      - Internal utilities"
        echo "  examples/      - Example code and demos"
        echo "  docs/          - Documentation"
        echo ""
        echo "For more information, see README.md and docs/TECHNICAL_REPORT.md"
        ;;
    *)
        echo "❌ Unknown command: $1"
        echo "Run './run.sh help' for usage information."
        exit 1
        ;;
esac
