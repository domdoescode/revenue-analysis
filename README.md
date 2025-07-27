# Followers to Revenue Analysis

A Go tool that analyzes game data from TSV files, providing comprehensive revenue correlation analysis for both follower count and game pricing strategies.

## Features

- **Dual Analysis Types**: Analyzes both followers-vs-revenue and price-vs-revenue correlations
- **Intelligent Bucketing**: 
  - Followers: 8 ranges from 0-5k to 500k+
  - Revenue: 8 ranges from $0-$25k to $1m+
  - Price: 11 ranges from $0-$5 to $50+ (with $5 increments)
- **Multiple Matrix Outputs**:
  - Count matrices showing raw game counts per bucket
  - Percentage likelihood matrices showing distribution probabilities
  - Cumulative likelihood matrices for followers analysis
  - Success likelihood analysis for price analysis (revenue >$100k)
- **Automatic File Organization**: Generates separate output files using input filename as prefix
- **Excel-Ready Format**: All outputs in TSV format for easy spreadsheet import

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

# Run the analysis (creates two output files)
./followers-to-revenue input/action-rpg.tsv

# Output files will be created automatically:
# - output/action-rpg-followers-vs-revenue.tsv
# - output/action-rpg-price-vs-revenue.tsv
```

## Output Files

The tool automatically generates two separate analysis files:

### 1. Followers vs Revenue Analysis (`{input-name}-followers-vs-revenue.tsv`)

Contains three comprehensive matrices:

#### Count Matrix
- Revenue buckets across x-axis (columns)
- Follower buckets along y-axis (rows)
- Raw count of games in each bucket combination

#### Percentage Likelihood Matrix  
- Same layout as count matrix
- Shows probability distribution: (Cell Count / Row Total) × 100%
- Answers: "What's the likelihood of reaching X revenue with Y followers?"

#### Cumulative Likelihood Matrix
- Shows probability of earning "at least X revenue" for each follower bracket
- Useful for understanding minimum revenue expectations

### 2. Price vs Revenue Analysis (`{input-name}-price-vs-revenue.tsv`)

Contains three analysis sections:

#### Count Matrix
- Revenue buckets across x-axis
- Price buckets along y-axis ($0-$5 through $50+)
- Raw count of games in each price-revenue combination

#### Percentage Likelihood Matrix
- Distribution probabilities for each price point
- Shows how revenue varies across different pricing strategies

#### Success Likelihood Analysis
- **Success Definition**: Revenue >$100k
- **Tabular Format**: Price Bracket | Total Games | Success Rate
- **Key Insight**: Identifies optimal pricing for revenue success
- **Example Output**:
  ```
  Price Bracket    Total Games in Bracket    Likelihood of Earning >$100k
  $45-$50         37                        78.38%
  $35-$40         61                        72.13%
  $25-$30         104                       61.54%
  ```
## Examples

### Followers vs Revenue Analysis Example

#### Count Matrix:
```
	$0-$25k	$25k-$50k	$50k-$100k	$100k-$250k	$250k-$500k	$500k-$750k	$750k-$1m	$1m+
0-5k	2484	199	131	60	8	0	0	0
5k-10k	8	16	30	56	51	11	3	6
10k-25k	0	1	6	19	49	26	24	36
25k-50k	0	1	0	1	3	3	3	63
50k-100k	0	0	0	0	1	0	1	50
100k-250k	0	0	0	0	0	0	0	40
250k-500k	0	0	0	0	0	0	0	8
500k+	0	0	0	0	0	0	0	4
```

#### Percentage Likelihood Matrix:
```
	$0-$25k	$25k-$50k	$50k-$100k	$100k-$250k	$250k-$500k	$500k-$750k	$750k-$1m	$1m+
0-5k	86.2%	6.9%	4.5%	2.1%	0.3%	0.0%	0.0%	0.0%
5k-10k	4.4%	8.8%	16.6%	30.9%	28.2%	6.1%	1.7%	3.3%
10k-25k	0.0%	0.6%	3.7%	11.8%	30.4%	16.1%	14.9%	22.4%
25k-50k	0.0%	1.4%	0.0%	1.4%	4.1%	4.1%	4.1%	85.1%
50k-100k	0.0%	0.0%	0.0%	0.0%	1.9%	0.0%	1.9%	96.2%
100k-250k	0.0%	0.0%	0.0%	0.0%	0.0%	0.0%	0.0%	100.0%
250k-500k	0.0%	0.0%	0.0%	0.0%	0.0%	0.0%	0.0%	100.0%
500k+	0.0%	0.0%	0.0%	0.0%	0.0%	0.0%	0.0%	100.0%
```

### Price vs Revenue Success Analysis Example

```
Price Bracket	Total Games in Bracket	Likelihood of Earning >$100k
$0-$5	1245	1.12%
$5-$10	818	4.28%
$10-$15	435	12.18%
$15-$20	402	32.84%
$20-$25	135	57.04%
$25-$30	104	61.54%
$30-$35	13	76.92%
$35-$40	61	72.13%
$40-$45	3	33.33%
$45-$50	37	78.38%
$50+	149	44.97%
```

**Key Insights from Above**:
- Games priced $45-$50 have the highest success rate (78.38%)
- Higher prices generally correlate with better revenue outcomes
- $40-$45 range has limited data (only 3 games)
- Sweet spot appears to be $25-$50 price range for maximizing >$100k revenue

## Input Format

The tool expects a TSV file with the following columns:
- **Column 2**: Game Title (for error reporting)
- **Column 4**: Game Price (float, 0-indexed as column 3)
- **Column 8**: Followers (integer, 0-indexed as column 7)
- **Column 11**: Net Revenue (float, may contain commas, 0-indexed as column 10)

### Sample Input Structure:
```
Title	Price	...	Followers	...	NetRevenue
Game A	19.99	...	15000	...	125,000
Game B	9.99	...	5000	...	45,000
```

## Dependencies

- Go 1.16 or higher
- Standard library packages only (no external dependencies)

## Project Structure

```
followers-to-revenue/
├── main.go                 # Main application logic
├── go.mod                  # Go module definition
├── Makefile               # Build automation
├── README.md              # This documentation
├── input/                 # Sample input files
│   ├── action-rpg.tsv
│   └── inventory-management.tsv
└── output/                # Generated analysis files
    ├── {input-name}-followers-vs-revenue.tsv
    └── {input-name}-price-vs-revenue.tsv
```

## Development

### Building
```bash
go build -o followers-to-revenue
```

### Testing with Sample Data
```bash
# Analyze action RPG games
./followers-to-revenue input/action-rpg.tsv

# Analyze inventory management games  
./followers-to-revenue input/inventory-management.tsv
```

### Adding New Input Files
1. Place TSV files in the `input/` directory
2. Ensure columns match expected format (price col 4, followers col 8, revenue col 11)
3. Run analysis: `./followers-to-revenue input/your-file.tsv`
4. Find results in `output/your-file-followers-vs-revenue.tsv` and `output/your-file-price-vs-revenue.tsv`
