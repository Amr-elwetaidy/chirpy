#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Function to build the application
build_app() {
    echo -e "${BLUE}Building application...${NC}"
    if go build -o out; then
        echo -e "${GREEN}Build successful!${NC}"
        return 0
    else
        echo -e "${RED}Build failed!${NC}"
        return 1
    fi
}

# Function to start the server
start_server() {
    echo -e "${GREEN}Starting server...${NC}"
    echo -e "${YELLOW}Press 'r' + Enter to restart, 'q' + Enter to quit${NC}"
    ./out &
    SERVER_PID=$!
}

# Function to stop the server
stop_server() {
    if [ ! -z "$SERVER_PID" ]; then
        echo -e "${YELLOW}Stopping server...${NC}"
        kill $SERVER_PID 2>/dev/null
        wait $SERVER_PID 2>/dev/null
        SERVER_PID=""
    fi
}

# Function to cleanup on exit
cleanup() {
    stop_server
    echo -e "${GREEN}Goodbye!${NC}"
    exit 0
}

# Trap signals for cleanup
trap cleanup SIGINT SIGTERM

# Main loop
while true; do
    # Build the application
    if ! build_app; then
        echo -e "${RED}Fix build errors and try again${NC}"
        exit 1
    fi

    # Start the server
    start_server

    # Wait for user input
    while true; do
        read -r input
        case $input in
            r|R)
                echo -e "${YELLOW}Restarting server...${NC}"
                stop_server
                break
                ;;
            q|Q)
                echo -e "${YELLOW}Shutting down...${NC}"
                cleanup
                ;;
            *)
                echo -e "${YELLOW}Press 'r' + Enter to restart, 'q' + Enter to quit${NC}"
                ;;
        esac
    done
done
