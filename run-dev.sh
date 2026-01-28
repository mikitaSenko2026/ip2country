#!/bin/bash
set -e

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${GREEN}Starting IP2Country service in development mode...${NC}"

# Check if .env exists, if not create from .env.example
if [ ! -f .env ]; then
    if [ -f .env.example ]; then
        echo -e "${YELLOW}Creating .env from .env.example...${NC}"
        cp .env.example .env
        echo -e "${GREEN}Created .env file. Please review and update if needed.${NC}"
    else
        echo -e "${RED}Error: .env.example not found!${NC}"
        exit 1
    fi
fi

# Load environment variables from .env
echo -e "${GREEN}Loading environment variables from .env...${NC}"
export $(grep -v '^#' .env | xargs)

# Display current configuration
echo -e "${GREEN}Configuration:${NC}"
echo "  PORT: ${PORT:-8080}"
echo "  LOG_LEVEL: ${LOG_LEVEL:-info}"
echo "  RATE_LIMITER_TYPE: ${RATE_LIMITER_TYPE:-memory}"
echo "  RATE_LIMIT_RPS: ${RATE_LIMIT_RPS:-10}"
echo "  DATASOURCE_PATH: ${DATASOURCE_PATH:-./data/ip_database.csv}"

# Check if datasource file exists
if [ ! -f "$DATASOURCE_PATH" ]; then
    echo -e "${RED}Error: Data source file not found at $DATASOURCE_PATH${NC}"
    exit 1
fi

echo ""
echo -e "${GREEN}Starting server...${NC}"
echo -e "${YELLOW}Press Ctrl+C to stop${NC}"
echo ""

go run main.go
