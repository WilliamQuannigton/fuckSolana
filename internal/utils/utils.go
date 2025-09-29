package utils

import (
	"fmt"
	"time"

	"github.com/gagliardetto/solana-go"
)

// FormatSOL converts lamports to SOL with proper formatting
func FormatSOL(lamports uint64) string {
	sol := float64(lamports) / float64(solana.LAMPORTS_PER_SOL)
	return fmt.Sprintf("%.9f SOL", sol)
}

// FormatLamports formats lamports with thousands separator
func FormatLamports(lamports uint64) string {
	return fmt.Sprintf("%d lamports", lamports)
}

// SOLToLamports converts SOL amount to lamports
func SOLToLamports(sol float64) uint64 {
	return uint64(sol * float64(solana.LAMPORTS_PER_SOL))
}

// LamportsToSOL converts lamports to SOL
func LamportsToSOL(lamports uint64) float64 {
	return float64(lamports) / float64(solana.LAMPORTS_PER_SOL)
}

// TimestampToTime converts Unix timestamp to time.Time
func TimestampToTime(timestamp int64) time.Time {
	return time.Unix(timestamp, 0)
}

// FormatAddress truncates address for display
func FormatAddress(address solana.PublicKey) string {
	addr := address.String()
	if len(addr) > 12 {
		return fmt.Sprintf("%s...%s", addr[:6], addr[len(addr)-6:])
	}
	return addr
}

// IsValidAddress checks if a string is a valid Solana address
func IsValidAddress(address string) bool {
	_, err := solana.PublicKeyFromBase58(address)
	return err == nil
}

// GenerateExplorerURL creates explorer URL for transaction or account
func GenerateExplorerURL(item string, itemType string, network string) string {
	baseURL := "https://explorer.solana.com"
	cluster := ""

	if network != "mainnet" {
		cluster = fmt.Sprintf("?cluster=%s", network)
	}

	switch itemType {
	case "tx", "transaction":
		return fmt.Sprintf("%s/tx/%s%s", baseURL, item, cluster)
	case "account", "address":
		return fmt.Sprintf("%s/address/%s%s", baseURL, item, cluster)
	case "block":
		return fmt.Sprintf("%s/block/%s%s", baseURL, item, cluster)
	default:
		return fmt.Sprintf("%s/%s%s", baseURL, item, cluster)
	}
}
