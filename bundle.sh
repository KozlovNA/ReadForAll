#!/bin/bash

OUTPUT_FILE="readforall_full_context.txt"
PROJECT_DIR="./book-reader" # The subdirectory where your code lives

# Clear the output file
> $OUTPUT_FILE

echo "--- PROJECT ARCHITECTURE ---" >> $OUTPUT_FILE
find . -maxdepth 4 -not -path '*/.*' >> $OUTPUT_FILE
echo -e "\n--- END OF ARCHITECTURE ---\n" >> $OUTPUT_FILE

# 1. Grab the root config files first
for root_file in "Dockerfile" "docker-compose.yml"; do
    if [ -f "$root_file" ]; then
        echo "--- FILE: $root_file ---" >> $OUTPUT_FILE
        cat "$root_file" >> $OUTPUT_FILE
        echo -e "\n--- END OF FILE ---\n" >> $OUTPUT_FILE
    fi
done

# 2. Grab everything inside the actual code directory
if [ -d "$PROJECT_DIR" ]; then
    # Find all Go, HTML, and SQL files inside the book-reader folder
    find "$PROJECT_DIR" -type f \( -name "*.go" -o -name "*.html" -o -name "*.sql" -o -name "go.mod" \) | while read -r file; do
        echo "--- FILE: $file ---" >> $OUTPUT_FILE
        cat "$file" >> $OUTPUT_FILE
        echo -e "\n--- END OF FILE ---\n" >> $OUTPUT_FILE
    done
else
    echo "Error: $PROJECT_DIR directory not found!"
fi

echo "Done! Now it should actually have your code. Check $OUTPUT_FILE again."