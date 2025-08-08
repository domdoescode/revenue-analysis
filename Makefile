.PHONY: build run clean

# Build the application
build:
	go build -o followers-to-revenue

# Run with the sample data
run: build
	./followers-to-revenue input/action-rpg.tsv
	./followers-to-revenue input/inventory-management.tsv

# Clean build artifacts
clean:
	rm -f followers-to-revenue output/*

# Show usage
help:
	@echo "Available targets:"
	@echo "  build   - Build the application"
	@echo "  run     - Build and run with sample data"
	@echo "  clean   - Remove build artifacts"
	@echo "  help    - Show this help message"
