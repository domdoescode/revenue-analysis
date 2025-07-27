.PHONY: build run clean test

# Build the application
build:
	go build -o followers-to-revenue

# Run with the sample data
run: build
	./followers-to-revenue input/action-rpg.tsv

# Run and save output to file
output: build
	./followers-to-revenue input/action-rpg.tsv > output.tsv
	@echo "Output saved to output.tsv"

# Clean build artifacts
clean:
	rm -f followers-to-revenue output.tsv

# Test the build
test: build
	@echo "Build successful - ready to process TSV files"

# Show usage
help:
	@echo "Available targets:"
	@echo "  build   - Build the application"
	@echo "  run     - Build and run with sample data"
	@echo "  output  - Build, run, and save output to file"
	@echo "  clean   - Remove build artifacts"
	@echo "  test    - Test that the application builds"
	@echo "  help    - Show this help message"
