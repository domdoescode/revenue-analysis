package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Game represents a single game entry from the TSV
type Game struct {
	Title       string
	Followers   int
	NetRevenue  float64
	Price       float64
}

// Bucket represents a follower/revenue bucket combination
type Bucket struct {
	FollowerRange string
	RevenueRange  string
	Count         int
}

// BucketKey is used as a map key for counting
type BucketKey struct {
	FollowerBucket string
	RevenueBucket  string
}

// PriceBucketKey is used as a map key for price-revenue counting
type PriceBucketKey struct {
	PriceBucket   string
	RevenueBucket string
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <input-tsv-file>\n", os.Args[0])
		os.Exit(1)
	}

	inputFile := os.Args[1]
	
	// Extract base filename without extension for output file prefix
	baseName := strings.TrimSuffix(filepath.Base(inputFile), filepath.Ext(inputFile))
	
	games, err := readTSV(inputFile)
	if err != nil {
		log.Fatalf("Error reading TSV file: %v", err)
	}

	buckets := processBuckets(games)
	priceBuckets := processPriceBuckets(games)
	
	outputFollowersVsRevenue(buckets, baseName)
	fmt.Printf("Followers vs Revenue analysis written to output/%s-followers-vs-revenue.tsv\n", baseName)
	
	outputPriceVsRevenue(priceBuckets, baseName)
	fmt.Printf("Price vs Revenue analysis written to output/%s-price-vs-revenue.tsv\n", baseName)
}

// readTSV reads the TSV file and extracts game data
func readTSV(filename string) ([]Game, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.Comma = '\t'
	reader.LazyQuotes = true

	var games []Game
	isHeader := true

	for {
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		// Skip header row
		if isHeader {
			isHeader = false
			continue
		}

		// Parse followers (column 8, 0-indexed as 7)
		followers, err := strconv.Atoi(record[7])
		if err != nil {
			log.Printf("Warning: could not parse followers for row: %v", record[1])
			continue
		}

		// Parse price (column 4, 0-indexed as 3)
		price, err := strconv.ParseFloat(record[3], 64)
		if err != nil {
			log.Printf("Warning: could not parse price for row: %v", record[1])
			continue
		}

		// Parse net revenue (column 11, 0-indexed as 10)
		// Remove commas and convert to float
		revenueStr := strings.ReplaceAll(record[10], ",", "")
		netRevenue, err := strconv.ParseFloat(revenueStr, 64)
		if err != nil {
			log.Printf("Warning: could not parse net revenue for row: %v", record[1])
			continue
		}

		game := Game{
			Title:      record[1],
			Followers:  followers,
			NetRevenue: netRevenue,
			Price:      price,
		}

		games = append(games, game)
	}

	return games, nil
}

// getFollowerBucket determines which follower bucket a count falls into
func getFollowerBucket(followers int) string {
	switch {
	case followers < 5000:
		return "0-5k"
	case followers < 10000:
		return "5k-10k"
	case followers < 25000:
		return "10k-25k"
	case followers < 50000:
		return "25k-50k"
	case followers < 100000:
		return "50k-100k"
	case followers < 250000:
		return "100k-250k"
	case followers < 500000:
		return "250k-500k"
	default:
		return "500k+"
	}
}

// getRevenueBucket determines which revenue bucket an amount falls into
func getRevenueBucket(revenue float64) string {
	switch {
	case revenue < 25000:
		return "$0-$25k"
	case revenue < 50000:
		return "$25k-$50k"
	case revenue < 100000:
		return "$50k-$100k"
	case revenue < 250000:
		return "$100k-$250k"
	case revenue < 500000:
		return "$250k-$500k"
	case revenue < 750000:
		return "$500k-$750k"
	case revenue < 1000000:
		return "$750k-$1m"
	default:
		return "$1m+"
	}
}

// getPriceBucket determines which price bucket an amount falls into
func getPriceBucket(price float64) string {
	switch {
	case price < 5:
		return "$0-$5"
	case price < 10:
		return "$5-$10"
	case price < 15:
		return "$10-$15"
	case price < 20:
		return "$15-$20"
	case price < 25:
		return "$20-$25"
	case price < 30:
		return "$25-$30"
	case price < 35:
		return "$30-$35"
	case price < 40:
		return "$35-$40"
	case price < 45:
		return "$40-$45"
	case price < 50:
		return "$45-$50"
	default:
		return "$50+"
	}
}

// processBuckets processes games and creates bucket counts
func processBuckets(games []Game) map[BucketKey]int {
	buckets := make(map[BucketKey]int)

	for _, game := range games {
		followerBucket := getFollowerBucket(game.Followers)
		revenueBucket := getRevenueBucket(game.NetRevenue)
		
		key := BucketKey{
			FollowerBucket: followerBucket,
			RevenueBucket:  revenueBucket,
		}
		
		buckets[key]++
	}

	return buckets
}

// processPriceBuckets processes games and creates price-revenue bucket counts
func processPriceBuckets(games []Game) map[PriceBucketKey]int {
	buckets := make(map[PriceBucketKey]int)

	for _, game := range games {
		priceBucket := getPriceBucket(game.Price)
		revenueBucket := getRevenueBucket(game.NetRevenue)
		
		key := PriceBucketKey{
			PriceBucket:   priceBucket,
			RevenueBucket: revenueBucket,
		}
		
		buckets[key]++
	}

	return buckets
}

// outputFollowersVsRevenue outputs the followers vs revenue analysis
func outputFollowersVsRevenue(buckets map[BucketKey]int, baseName string) {
	// Create output file with base name prefix
	filename := fmt.Sprintf("output/%s-followers-vs-revenue.tsv", baseName)
	file, err := os.Create(filename)
	if err != nil {
		log.Fatalf("Error creating followers vs revenue output file: %v", err)
	}
	defer file.Close()

	// Define the order of buckets for consistent output
	followerBuckets := []string{"0-5k", "5k-10k", "10k-25k", "25k-50k", "50k-100k", "100k-250k", "250k-500k", "500k+"}
	revenueBuckets := []string{"$0-$25k", "$25k-$50k", "$50k-$100k", "$100k-$250k", "$250k-$500k", "$500k-$750k", "$750k-$1m", "$1m+"}

	// Calculate row totals for percentage calculations
	rowTotals := make(map[string]int)
	for _, followerBucket := range followerBuckets {
		total := 0
		for _, revenueBucket := range revenueBuckets {
			key := BucketKey{
				FollowerBucket: followerBucket,
				RevenueBucket:  revenueBucket,
			}
			total += buckets[key]
		}
		rowTotals[followerBucket] = total
	}

	// Print count matrix
	fmt.Fprintln(file, "Followers vs Revenue Count Matrix:")
	fmt.Fprint(file, "\t") // Empty cell for top-left corner
	for i, revenueBucket := range revenueBuckets {
		fmt.Fprint(file, revenueBucket)
		if i < len(revenueBuckets)-1 {
			fmt.Fprint(file, "\t")
		}
	}
	fmt.Fprint(file, "\n")

	// Print each follower bucket row with counts
	for _, followerBucket := range followerBuckets {
		fmt.Fprint(file, followerBucket) // Y-axis label (follower bucket)
		
		for _, revenueBucket := range revenueBuckets {
			key := BucketKey{
				FollowerBucket: followerBucket,
				RevenueBucket:  revenueBucket,
			}
			
			count := buckets[key] // Will be 0 if key doesn't exist
			fmt.Fprintf(file, "\t%d", count)
		}
		fmt.Fprint(file, "\n")
	}

	// Print percentage likelihood matrix
	fmt.Fprint(file, "\n\nFollowers vs Revenue Percentage Likelihood Matrix:\n")
	fmt.Fprint(file, "\t") // Empty cell for top-left corner
	for i, revenueBucket := range revenueBuckets {
		fmt.Fprint(file, revenueBucket)
		if i < len(revenueBuckets)-1 {
			fmt.Fprint(file, "\t")
		}
	}
	fmt.Fprint(file, "\n")

	// Print each follower bucket row with percentages
	for _, followerBucket := range followerBuckets {
		fmt.Fprint(file, followerBucket) // Y-axis label (follower bucket)
		
		rowTotal := rowTotals[followerBucket]
		
		for _, revenueBucket := range revenueBuckets {
			key := BucketKey{
				FollowerBucket: followerBucket,
				RevenueBucket:  revenueBucket,
			}
			
			count := buckets[key] // Will be 0 if key doesn't exist
			percentage := 0.0
			if rowTotal > 0 {
				percentage = float64(count) / float64(rowTotal) * 100.0
			}
			fmt.Fprintf(file, "\t%.1f%%", percentage)
		}
		fmt.Fprint(file, "\n")
	}

	// Print followers-revenue cumulative percentage likelihood matrix
	fmt.Fprint(file, "\n\nFollowers vs Revenue Cumulative Likelihood Matrix:\n")
	fmt.Fprint(file, "\t") // Empty cell for top-left corner
	for i, revenueBucket := range revenueBuckets {
		fmt.Fprint(file, revenueBucket)
		if i < len(revenueBuckets)-1 {
			fmt.Fprint(file, "\t")
		}
	}
	fmt.Fprint(file, "\n")

	// Print each follower bucket row with cumulative percentages
	for _, followerBucket := range followerBuckets {
		fmt.Fprint(file, followerBucket) // Y-axis label (follower bucket)
		
		rowTotal := rowTotals[followerBucket]
		
		for i := range revenueBuckets {
			// Calculate cumulative count from this bucket onwards
			cumulativeCount := 0
			for j := i; j < len(revenueBuckets); j++ {
				key := BucketKey{
					FollowerBucket: followerBucket,
					RevenueBucket:  revenueBuckets[j],
				}
				cumulativeCount += buckets[key]
			}
			
			// Calculate cumulative percentage
			cumulativePercentage := 0.0
			if rowTotal > 0 {
				cumulativePercentage = float64(cumulativeCount) / float64(rowTotal) * 100.0
			}
			fmt.Fprintf(file, "\t%.1f%%", cumulativePercentage)
		}
		fmt.Fprint(file, "\n")
	}
}

// outputPriceVsRevenue outputs the price vs revenue analysis  
func outputPriceVsRevenue(priceBuckets map[PriceBucketKey]int, baseName string) {
	// Create output file with base name prefix
	filename := fmt.Sprintf("output/%s-price-vs-revenue.tsv", baseName)
	file, err := os.Create(filename)
	if err != nil {
		log.Fatalf("Error creating price vs revenue output file: %v", err)
	}
	defer file.Close()

	// Define the order of buckets for consistent output
	revenueBuckets := []string{"$0-$25k", "$25k-$50k", "$50k-$100k", "$100k-$250k", "$250k-$500k", "$500k-$750k", "$750k-$1m", "$1m+"}
	priceBucketLabels := []string{"$0-$5", "$5-$10", "$10-$15", "$15-$20", "$20-$25", "$25-$30", "$30-$35", "$35-$40", "$40-$45", "$45-$50", "$50+"}

	// Calculate price row totals for percentage calculations
	priceRowTotals := make(map[string]int)
	for _, priceBucket := range priceBucketLabels {
		total := 0
		for _, revenueBucket := range revenueBuckets {
			key := PriceBucketKey{
				PriceBucket:   priceBucket,
				RevenueBucket: revenueBucket,
			}
			total += priceBuckets[key]
		}
		priceRowTotals[priceBucket] = total
	}

	// Print price-revenue count matrix
	fmt.Fprint(file, "Price vs Revenue Count Matrix:\n")
	fmt.Fprint(file, "\t") // Empty cell for top-left corner
	for i, revenueBucket := range revenueBuckets {
		fmt.Fprint(file, revenueBucket)
		if i < len(revenueBuckets)-1 {
			fmt.Fprint(file, "\t")
		}
	}
	fmt.Fprint(file, "\n")

	// Print each price bucket row with counts
	for _, priceBucket := range priceBucketLabels {
		fmt.Fprint(file, priceBucket) // Y-axis label (price bucket)
		
		for _, revenueBucket := range revenueBuckets {
			key := PriceBucketKey{
				PriceBucket:   priceBucket,
				RevenueBucket: revenueBucket,
			}
			
			count := priceBuckets[key] // Will be 0 if key doesn't exist
			fmt.Fprintf(file, "\t%d", count)
		}
		fmt.Fprint(file, "\n")
	}

	// Print price-revenue percentage likelihood matrix
	fmt.Fprint(file, "\n\nPrice vs Revenue Percentage Likelihood Matrix:\n")
	fmt.Fprint(file, "\t") // Empty cell for top-left corner
	for i, revenueBucket := range revenueBuckets {
		fmt.Fprint(file, revenueBucket)
		if i < len(revenueBuckets)-1 {
			fmt.Fprint(file, "\t")
		}
	}
	fmt.Fprint(file, "\n")

	// Print each price bucket row with percentages
	for _, priceBucket := range priceBucketLabels {
		fmt.Fprint(file, priceBucket) // Y-axis label (price bucket)
		
		rowTotal := priceRowTotals[priceBucket]
		
		for _, revenueBucket := range revenueBuckets {
			key := PriceBucketKey{
				PriceBucket:   priceBucket,
				RevenueBucket: revenueBucket,
			}
			
			count := priceBuckets[key] // Will be 0 if key doesn't exist
			percentage := 0.0
			if rowTotal > 0 {
				percentage = float64(count) / float64(rowTotal) * 100.0
			}
			fmt.Fprintf(file, "\t%.1f%%", percentage)
		}
		fmt.Fprint(file, "\n")
	}

	// Print price-revenue success likelihood matrix
	fmt.Fprint(file, "\n\nPrice vs Revenue Success Likelihood (Revenue > $100k):\n")
	fmt.Fprint(file, "Price Bracket\tTotal Games in Bracket\tLikelihood of Earning >$100k\n")

	// Print each price bucket row with total games and success percentage
	for _, priceBucket := range priceBucketLabels {
		rowTotal := priceRowTotals[priceBucket]
		
		// Calculate success count (revenue > $100k)
		// Success columns are: $100k-$250k, $250k-$500k, $500k-$750k, $750k-$1m, $1m+
		successCount := 0
		successBuckets := []string{"$100k-$250k", "$250k-$500k", "$500k-$750k", "$750k-$1m", "$1m+"}
		for _, successBucket := range successBuckets {
			key := PriceBucketKey{
				PriceBucket:   priceBucket,
				RevenueBucket: successBucket,
			}
			successCount += priceBuckets[key]
		}
		
		// Calculate success percentage
		successPercentage := 0.0
		if rowTotal > 0 {
			successPercentage = float64(successCount) / float64(rowTotal) * 100.0
		}
		fmt.Fprintf(file, "%s\t%d\t%.2f%%\n", priceBucket, rowTotal, successPercentage)
	}
}
