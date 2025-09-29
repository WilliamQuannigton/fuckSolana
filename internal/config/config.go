package config

import (
	"github.com/gagliardetto/solana-go/rpc"
)

// Config holds application configuration
type Config struct {
	// RPC endpoint configuration
	RPCEndpoint string
	WSEndpoint  string
	Network     string
}

// NetworkConfig defines network-specific settings
type NetworkConfig struct {
	RPC      string
	WS       string
	Explorer string
}

var (
	// DevNet configuration
	DevNet = NetworkConfig{
		RPC:      rpc.DevNet_RPC,
		WS:       rpc.DevNet_WS,
		Explorer: "https://explorer.solana.com",
	}

	// TestNet configuration
	TestNet = NetworkConfig{
		RPC:      rpc.TestNet_RPC,
		WS:       rpc.TestNet_WS,
		Explorer: "https://explorer.solana.com",
	}

	// MainNet configuration
	MainNet = NetworkConfig{
		RPC:      rpc.MainNetBeta_RPC,
		WS:       rpc.MainNetBeta_WS,
		Explorer: "https://explorer.solana.com",
	}
)

// GetDefaultConfig returns default configuration for development
func GetDefaultConfig() *Config {
	return &Config{
		RPCEndpoint: DevNet.RPC,
		WSEndpoint:  DevNet.WS,
		Network:     "devnet",
	}
}

// GetNetworkConfig returns configuration for specified network
func GetNetworkConfig(network string) NetworkConfig {
	switch network {
	case "mainnet":
		return MainNet
	case "testnet":
		return TestNet
	default:
		return DevNet
	}
}
