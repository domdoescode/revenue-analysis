# Followers to Revenue Analysis

A Go tool that analyzes game data from TSV files, bucketing games by follower count and revenue into predefined ranges.

## Features

- Reads TSV files containing game data
- Buckets followers into 8 ranges: 0-5k, 5k-10k, 10k-25k, 25k-50k, 50k-100k, 100k-250k, 250k-500k, 500k+
- Buckets revenue into 8 ranges: $0-$25k, $25k-$50k, $50k-$100k, $100k-$250k, $250k-$500k, $500k-$750k, $750k-$1m, $1m+
- Outputs results in TSV format showing game count and percentage likelihood for each bucket combination

## Usage

### Using Make (recommended)
```bash
# Build the project
make build

# Build and run with sample data
make run

# Build, run, and save output to file
make output

# Clean build artifacts
make clean
```

### Manual Build and Run
```bash
# Build the project
go build -o followers-to-revenue

# Run the analysis
./followers-to-revenue input/action-rpg.tsv

# Save output to file
./followers-to-revenue input/action-rpg.tsv > output.tsv
```

## Output Format

The tool outputs two matrices in TSV format that can be easily imported into Excel:

### 1. Game Count Matrix
- Revenue buckets are displayed across the x-axis (columns)
- Follower buckets are displayed along the y-axis (rows)  
- Each cell contains the count of games in that bucket combination

### 2. Percentage Likelihood Matrix
- Same layout as the count matrix
- Each cell shows the percentage likelihood of reaching that revenue tier for the given follower count
- Calculated as: (Individual Cell Count / Total Row Count) × 100%

## Example

### Game Count Matrix:
```
	$0-$25k	$25k-$50k	$50k-$100k	$100k-$250k	$250k-$500k	$500k-$750k	$750k-$1m	$1m+
0-5k	2484	199	131	60	8	0	0	0
5k-10k	8	16	30	56	51	11	3	6
10k-25k	1	1	6	19	49	26	24	36
25k-50k	1	1	0	1	3	3	3	63
50k-100k	0	0	0	0	1	0	1	50
100k-250k	0	0	0	0	0	0	0	40
250k-500k	0	0	0	0	0	0	0	8
500k+	0	0	0	0	0	0	0	4
```

### Percentage Likelihood Matrix:
```
	$0-$25k	$25k-$50k	$50k-$100k	$100k-$250k	$250k-$500k	$500k-$750k	$750k-$1m	$1m+
0-5k	86.2%	6.9%	4.5%	2.1%	0.3%	0.0%	0.0%	0.0%
5k-10k	4.4%	8.8%	16.6%	30.9%	28.2%	6.1%	1.7%	3.3%
10k-25k	0.6%	0.6%	3.7%	11.8%	30.4%	16.1%	14.9%	22.4%
25k-50k	1.4%	1.4%	0.0%	1.4%	4.1%	4.1%	4.1%	85.1%
50k-100k	0.0%	0.0%	0.0%	0.0%	1.9%	0.0%	1.9%	96.2%
100k-250k	0.0%	0.0%	0.0%	0.0%	0.0%	0.0%	0.0%	100.0%
250k-500k	0.0%	0.0%	0.0%	0.0%	0.0%	0.0%	0.0%	100.0%
500k+	0.0%	0.0%	0.0%	0.0%	0.0%	0.0%	0.0%	100.0%
```

## Input Format

The tool expects a TSV file with the following columns (minimum):
- Column 8: Followers (integer)
- Column 11: Net Revenue (float, may contain commas)
