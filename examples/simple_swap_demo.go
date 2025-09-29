package examples

import (
	"context"
	"fmt"
	"log"

	"solana-go-assignment/internal/config"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/rpc"

	// "solana-go-assignment/internal/utils" // Unused for now
	"solana-go-assignment/pkg/contract"
)

// RunSimpleSwapDemo demonstrates simplified token swap contract interactions
func RunSimpleSwapDemo() {
	ctx := context.Background()

	// Get configuration
	cfg := config.GetDefaultConfig()
	fmt.Printf("🌐 Simple Token Swap Demo on %s network\n", cfg.Network)
	fmt.Printf("📡 RPC Endpoint: %s\n\n", cfg.RPCEndpoint)

	// Create RPC client
	rpcClient := rpc.New(cfg.RPCEndpoint)

	// Demo token swap program (using a mock program ID for demonstration)
	programID := solana.MustPublicKeyFromBase58("SwAPsm2E2J4G9G5sMj5v4yrjrWxzfMYW9dL1dKKS5HF") // Example program ID

	// Create simple swap client
	swapClient := contract.NewSimpleSwapClient(rpcClient, programID)

	fmt.Println("=== Simplified Solana Token Swap Demo ===\n")

	// 1. Initialize swap pool (simulation)
	fmt.Println("1. 🏊 Initializing Token Swap Pool")
	err := demonstrateSimplePoolInitialization(ctx, swapClient)
	if err != nil {
		log.Printf("Pool initialization error: %v", err)
	}
	fmt.Println()

	// 2. Create swap instruction
	fmt.Println("2. 🔄 Creating Token Swap Instructions")
	err = demonstrateSimpleSwapInstructions(ctx, swapClient)
	if err != nil {
		log.Printf("Swap instruction error: %v", err)
	}
	fmt.Println()

	// 3. Liquidity operations
	fmt.Println("3. 💧 Liquidity Pool Operations")
	err = demonstrateSimpleLiquidityOperations(ctx, swapClient)
	if err != nil {
		log.Printf("Liquidity operation error: %v", err)
	}
	fmt.Println()

	// 4. Pool analysis
	fmt.Println("4. 📊 Pool Analysis & Calculations")
	err = demonstrateSimplePoolAnalysis(ctx, swapClient)
	if err != nil {
		log.Printf("Pool analysis error: %v", err)
	}
	fmt.Println()

	fmt.Println("✅ Simple token swap demo completed!")
}

// demonstrateSimplePoolInitialization shows how to initialize a token swap pool
func demonstrateSimplePoolInitialization(ctx context.Context, swapClient *contract.SimpleSwapClient) error {
	// Generate test keypairs
	payer := solana.NewWallet()

	// Mock token mints (in real scenario, these would be existing SPL tokens)
	tokenAMint := solana.MustPublicKeyFromBase58("EPjFWdd5AufqSSqeM2qN1xzybapC8G4wEGGkZwyTDt1v") // USDC
	tokenBMint := solana.MustPublicKeyFromBase58("Es9vMFrzaCERmJfrF4H2FYD4KCoNkY11McCe8BenwNYB") // USDT

	fmt.Printf("   Payer: %s\n", payer.PublicKey())
	fmt.Printf("   Token A Mint (USDC): %s\n", formatAddress(tokenAMint.String()))
	fmt.Printf("   Token B Mint (USDT): %s\n", formatAddress(tokenBMint.String()))

	// Pool configuration
	tradeFeeNumerator := uint64(25) // 0.25%
	tradeFeeDenominator := uint64(10000)

	fmt.Printf("   📊 Pool Configuration:\n")
	fmt.Printf("      Trade Fee: %.2f%%\n", float64(tradeFeeNumerator)/float64(tradeFeeDenominator)*100)

	// Create initialization transaction
	tx, err := swapClient.InitializeSwapPool(
		ctx,
		payer.PrivateKey,
		tokenAMint,
		tokenBMint,
		tradeFeeNumerator, tradeFeeDenominator,
	)
	if err != nil {
		return fmt.Errorf("failed to create initialization transaction: %w", err)
	}

	fmt.Printf("   ✅ Initialization transaction created\n")
	fmt.Printf("   Transaction size: %d bytes (approx)\n", len(tx.Message.AccountKeys)*32)
	fmt.Printf("   Instructions: %d\n", len(tx.Message.Instructions))
	fmt.Printf("   Account keys: %d\n", len(tx.Message.AccountKeys))

	// Show program info
	programInfo := swapClient.GetProgramInfo()
	fmt.Printf("   🏗️  Program Details:\n")
	fmt.Printf("      Program ID: %s\n", formatAddress(programInfo.ProgramID.String()))
	fmt.Printf("      Swap Authority: %s\n", formatAddress(programInfo.SwapAuthority.String()))
	fmt.Printf("      Token A Vault: %s\n", formatAddress(programInfo.TokenAVault.String()))
	fmt.Printf("      Token B Vault: %s\n", formatAddress(programInfo.TokenBVault.String()))
	fmt.Printf("      Pool Mint: %s\n", formatAddress(programInfo.PoolMint.String()))

	return nil
}

// demonstrateSimpleSwapInstructions shows how to create swap instructions
func demonstrateSimpleSwapInstructions(ctx context.Context, swapClient *contract.SimpleSwapClient) error {
	// Generate test accounts
	userWallet := solana.NewWallet()
	userTokenAAccount := solana.NewWallet().PublicKey()
	userTokenBAccount := solana.NewWallet().PublicKey()

	fmt.Printf("   User Wallet: %s\n", userWallet.PublicKey())
	fmt.Printf("   User Token A Account: %s\n", formatAddress(userTokenAAccount.String()))
	fmt.Printf("   User Token B Account: %s\n", formatAddress(userTokenBAccount.String()))

	// Swap parameters
	swapParams := contract.SwapParams{
		AmountIn:         1000000, // 1 USDC (6 decimals)
		MinimumAmountOut: 990000,  // 0.99 USDT minimum (slippage tolerance)
	}

	fmt.Printf("   💱 Swap Details:\n")
	fmt.Printf("      Amount In: %s USDC\n", formatTokenAmount(swapParams.AmountIn, 6))
	fmt.Printf("      Minimum Amount Out: %s USDT\n", formatTokenAmount(swapParams.MinimumAmountOut, 6))
	fmt.Printf("      Slippage Tolerance: %.2f%%\n",
		(1.0-float64(swapParams.MinimumAmountOut)/float64(swapParams.AmountIn))*100)

	// Create swap instruction
	swapInstruction, err := swapClient.CreateSwapInstruction(
		userWallet.PublicKey(),
		userTokenAAccount,
		userTokenBAccount,
		swapParams,
	)
	if err != nil {
		return fmt.Errorf("failed to create swap instruction: %w", err)
	}

	fmt.Printf("   ✅ Swap instruction created\n")
	instructionData, _ := swapInstruction.Data()
	fmt.Printf("   Instruction data: %d bytes\n", len(instructionData))

	// Show account roles
	fmt.Printf("   📋 Account Roles:\n")
	accounts := swapInstruction.Accounts()
	if len(accounts) >= 5 {
		fmt.Printf("      0. Swap Authority: %s\n", formatAddress(accounts[0].PublicKey.String()))
		fmt.Printf("      1. User Authority: %s (signer)\n", formatAddress(accounts[1].PublicKey.String()))
		fmt.Printf("      2. Source Token Account: %s\n", formatAddress(accounts[2].PublicKey.String()))
		fmt.Printf("      3. Token A Vault: %s\n", formatAddress(accounts[3].PublicKey.String()))
		fmt.Printf("      4. Token B Vault: %s\n", formatAddress(accounts[4].PublicKey.String()))
	}

	return nil
}

// demonstrateSimpleLiquidityOperations shows liquidity deposit and withdrawal
func demonstrateSimpleLiquidityOperations(ctx context.Context, swapClient *contract.SimpleSwapClient) error {
	// Generate test accounts
	userWallet := solana.NewWallet()
	userTokenAAccount := solana.NewWallet().PublicKey()
	userTokenBAccount := solana.NewWallet().PublicKey()
	userPoolTokenAccount := solana.NewWallet().PublicKey()

	fmt.Printf("   Liquidity Provider: %s\n", userWallet.PublicKey())
	fmt.Printf("   Pool Token Account: %s\n", formatAddress(userPoolTokenAccount.String()))

	// Deposit parameters
	depositParams := contract.DepositParams{
		TokenAAmount:  5000000, // 5 USDC
		TokenBAmount:  5000000, // 5 USDT
		MinPoolTokens: 4900000, // Minimum pool tokens expected
	}

	fmt.Printf("   💧 Liquidity Deposit:\n")
	fmt.Printf("      Token A Amount: %s USDC\n", formatTokenAmount(depositParams.TokenAAmount, 6))
	fmt.Printf("      Token B Amount: %s USDT\n", formatTokenAmount(depositParams.TokenBAmount, 6))
	fmt.Printf("      Min Pool Tokens: %s\n", formatTokenAmount(depositParams.MinPoolTokens, 9))

	// Create deposit instruction
	depositInstruction, err := swapClient.CreateDepositInstruction(
		userWallet.PublicKey(),
		userTokenAAccount,
		userTokenBAccount,
		userPoolTokenAccount,
		depositParams,
	)
	if err != nil {
		return fmt.Errorf("failed to create deposit instruction: %w", err)
	}

	fmt.Printf("   ✅ Deposit instruction created\n")
	depositData, _ := depositInstruction.Data()
	fmt.Printf("   Instruction data: %d bytes\n", len(depositData))

	// Withdraw parameters
	withdrawParams := contract.WithdrawParams{
		PoolTokenAmount: 2500000, // 2.5 pool tokens
		MinTokenAAmount: 2400000, // Minimum 2.4 USDC
		MinTokenBAmount: 2400000, // Minimum 2.4 USDT
	}

	fmt.Printf("   💧 Liquidity Withdrawal:\n")
	fmt.Printf("      Pool Token Amount: %s\n", formatTokenAmount(withdrawParams.PoolTokenAmount, 9))
	fmt.Printf("      Min Token A: %s USDC\n", formatTokenAmount(withdrawParams.MinTokenAAmount, 6))
	fmt.Printf("      Min Token B: %s USDT\n", formatTokenAmount(withdrawParams.MinTokenBAmount, 6))

	// Create withdraw instruction
	withdrawInstruction, err := swapClient.CreateWithdrawInstruction(
		userWallet.PublicKey(),
		userPoolTokenAccount,
		userTokenAAccount,
		userTokenBAccount,
		withdrawParams,
	)
	if err != nil {
		return fmt.Errorf("failed to create withdraw instruction: %w", err)
	}

	fmt.Printf("   ✅ Withdraw instruction created\n")
	withdrawData, _ := withdrawInstruction.Data()
	fmt.Printf("   Instruction data: %d bytes\n", len(withdrawData))

	return nil
}

// demonstrateSimplePoolAnalysis shows pool calculations and analysis
func demonstrateSimplePoolAnalysis(ctx context.Context, swapClient *contract.SimpleSwapClient) error {
	// Get pool info
	poolInfo, err := swapClient.GetSwapPoolInfo(ctx)
	if err != nil {
		return fmt.Errorf("failed to get pool info: %w", err)
	}

	fmt.Printf("   📊 Current Pool State:\n")
	fmt.Printf("      Token A Reserve: %s USDC\n", formatTokenAmount(poolInfo.TokenABalance, 6))
	fmt.Printf("      Token B Reserve: %s USDT\n", formatTokenAmount(poolInfo.TokenBBalance, 6))

	// Calculate current price
	priceAToB := float64(poolInfo.TokenBBalance) / float64(poolInfo.TokenABalance)
	priceBToA := float64(poolInfo.TokenABalance) / float64(poolInfo.TokenBBalance)

	fmt.Printf("   💰 Current Prices:\n")
	fmt.Printf("      1 USDC = %.6f USDT\n", priceAToB)
	fmt.Printf("      1 USDT = %.6f USDC\n", priceBToA)

	// Swap calculations with different amounts
	testAmounts := []uint64{1000000, 10000000, 100000000} // 1, 10, 100 USDC
	tradeFeeNumerator := uint64(25)
	tradeFeeDenominator := uint64(10000)

	fmt.Printf("   🔄 Swap Simulations:\n")
	for _, amount := range testAmounts {
		output := swapClient.CalculateSwapOutput(
			amount,
			poolInfo.TokenABalance,
			poolInfo.TokenBBalance,
			tradeFeeNumerator,
			tradeFeeDenominator,
		)

		priceImpact := calculatePriceImpact(amount, poolInfo.TokenABalance, poolInfo.TokenBBalance, output)

		fmt.Printf("      %s USDC → %s USDT (Price Impact: %.2f%%)\n",
			formatTokenAmount(amount, 6),
			formatTokenAmount(output, 6),
			priceImpact*100)
	}

	// Pool statistics
	tvl := (float64(poolInfo.TokenABalance)/1000000 + float64(poolInfo.TokenBBalance)/1000000) // Assuming 1:1 USD value
	fmt.Printf("   📈 Pool Statistics:\n")
	fmt.Printf("      Total Value Locked (TVL): $%.2f\n", tvl)
	fmt.Printf("      Daily Fee (0.25%% of volume): Varies by volume\n")

	return nil
}

// Helper function to format token amounts with decimals
func formatTokenAmount(amount uint64, decimals int) string {
	divisor := uint64(1)
	for i := 0; i < decimals; i++ {
		divisor *= 10
	}

	whole := amount / divisor
	fractional := amount % divisor

	if decimals == 0 {
		return fmt.Sprintf("%d", whole)
	}

	formatStr := fmt.Sprintf("%%d.%%0%dd", decimals)
	return fmt.Sprintf(formatStr, whole, fractional)
}

// Helper function to format addresses
func formatAddress(address string) string {
	if len(address) > 12 {
		return fmt.Sprintf("%s...%s", address[:6], address[len(address)-6:])
	}
	return address
}

// Calculate price impact for a swap
func calculatePriceImpact(inputAmount, inputReserve, outputReserve, outputAmount uint64) float64 {
	if inputReserve == 0 || outputReserve == 0 || inputAmount == 0 {
		return 0
	}

	// Current price
	currentPrice := float64(outputReserve) / float64(inputReserve)

	// Execution price
	executionPrice := float64(outputAmount) / float64(inputAmount)

	// Price impact
	return (currentPrice - executionPrice) / currentPrice
}
