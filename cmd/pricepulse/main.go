package main

import (
	"flag"
	"fmt"
	"os"

	"pricepulse/pkg/config"
)

func main() {
	var (
		version = flag.Bool("version", false, "Show version information")
		help    = flag.Bool("help", false, "Show help")
	)
	flag.Parse()

	if *version {
		fmt.Println("PricePulse v1.0.0")
		fmt.Println("A scalable price tracking system for crypto, stocks, and commodities")
		os.Exit(0)
	}

	if *help {
		showHelp()
		os.Exit(0)
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Printf("Error loading configuration: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("PricePulse - Price Tracking Application")
	fmt.Printf("Environment: %s\n", cfg.Environment)
	fmt.Printf("Project ID: %s\n", cfg.ProjectID)
	fmt.Println()
	fmt.Println("Available commands:")
	fmt.Println("  ingestion  - Start price data ingestion service")
	fmt.Println("  api        - Start REST API service")
	fmt.Println("  backfill   - Backfill historical price data")
	fmt.Println("  dataflow   - Run Dataflow processing pipeline")
	fmt.Println()
	fmt.Println("Run './bin/<command>' to start a specific service")
}

func showHelp() {
	fmt.Println("PricePulse - Price Tracking Application")
	fmt.Println()
	fmt.Println("USAGE:")
	fmt.Println("  pricepulse [flags]")
	fmt.Println()
	fmt.Println("FLAGS:")
	fmt.Println("  -version    Show version information")
	fmt.Println("  -help       Show this help message")
	fmt.Println()
	fmt.Println("SERVICES:")
	fmt.Println("  ingestion   Start price data ingestion service")
	fmt.Println("  api         Start REST API service")
	fmt.Println("  backfill    Backfill historical price data")
	fmt.Println("  dataflow    Run Dataflow processing pipeline")
	fmt.Println()
	fmt.Println("EXAMPLES:")
	fmt.Println("  ./bin/ingestion                    # Start ingestion service")
	fmt.Println("  ./bin/api                          # Start API service")
	fmt.Println("  ./bin/backfill -symbol=BTCUSDT -source=binance -start=2024-01-01T00:00:00Z -end=2024-01-02T00:00:00Z")
	fmt.Println()
	fmt.Println("For more information, see the README.md file")
}