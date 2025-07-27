package main

import (
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"strconv"
	"strings"
)

// Game represents a single game entry from the TSV
type Game struct {
	Title       string
	Followers   int
	NetRevenue  float64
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

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: %s <input-tsv-file>\n", os.Args[0])
		os.Exit(1)
	}

	inputFile := os.Args[1]
	
	games, err := readTSV(inputFile)
	if err != nil {
		log.Fatalf("Error reading TSV file: %v", err)
	}

	buckets := processBuckets(games)
	outputTSV(buckets)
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

// outputTSV outputs the results in matrix TSV format for Excel import
func outputTSV(buckets map[BucketKey]int) {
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
	fmt.Println("Game Count Matrix:")
	fmt.Print("\t") // Empty cell for top-left corner
	for i, revenueBucket := range revenueBuckets {
		fmt.Print(revenueBucket)
		if i < len(revenueBuckets)-1 {
			fmt.Print("\t")
		}
	}
	fmt.Print("\n")

	// Print each follower bucket row with counts
	for _, followerBucket := range followerBuckets {
		fmt.Print(followerBucket) // Y-axis label (follower bucket)
		
		for _, revenueBucket := range revenueBuckets {
			key := BucketKey{
				FollowerBucket: followerBucket,
				RevenueBucket:  revenueBucket,
			}
			
			count := buckets[key] // Will be 0 if key doesn't exist
			fmt.Printf("\t%d", count)
		}
		fmt.Print("\n")
	}

	// Print percentage likelihood matrix
	fmt.Print("\n\nPercentage Likelihood Matrix:\n")
	fmt.Print("\t") // Empty cell for top-left corner
	for i, revenueBucket := range revenueBuckets {
		fmt.Print(revenueBucket)
		if i < len(revenueBuckets)-1 {
			fmt.Print("\t")
		}
	}
	fmt.Print("\n")

	// Print each follower bucket row with percentages
	for _, followerBucket := range followerBuckets {
		fmt.Print(followerBucket) // Y-axis label (follower bucket)
		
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
			fmt.Printf("\t%.1f%%", percentage)
		}
		fmt.Print("\n")
	}
}
