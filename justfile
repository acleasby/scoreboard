# Build frontend and Go binary
build:
    cd frontend && npm run build
    go build -o scoreboard .

# Run Go tests
test:
    go test ./...

# Remove build artifacts
clean:
    rm -f scoreboard
    rm -rf frontend/dist

# Build and run the server
run: build
    ./scoreboard

# Build Docker image
docker:
    docker build -t scoreboard .
