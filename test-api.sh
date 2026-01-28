#!/bin/bash

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

PORT=${1:-8080}
BASE_URL="http://localhost:$PORT"

echo -e "${BLUE}Testing IP2Country API on $BASE_URL${NC}"
echo ""

# Test /health (returns plain text "OK")
echo -e "${YELLOW}1. Testing /health${NC}"
curl -s "$BASE_URL/health"
echo ""
echo ""

# Test /ready (returns plain text "OK")
echo -e "${YELLOW}2. Testing /ready${NC}"
curl -s "$BASE_URL/ready"
echo ""
echo ""

# Test /v1/find-country with valid IP
echo -e "${YELLOW}3. Testing /v1/find-country with valid IP (2.22.233.255)${NC}"
curl -s "$BASE_URL/v1/find-country?ip=2.22.233.255" | jq .
echo ""

# Test /v1/find-country with another valid IP
echo -e "${YELLOW}4. Testing /v1/find-country with valid IP (8.8.8.8)${NC}"
curl -s "$BASE_URL/v1/find-country?ip=8.8.8.8" | jq .
echo ""

# Test /v1/find-country with invalid IP
echo -e "${YELLOW}5. Testing /v1/find-country with invalid IP${NC}"
curl -s "$BASE_URL/v1/find-country?ip=invalid" | jq .
echo ""

# Test /v1/find-country with IP not in database
echo -e "${YELLOW}6. Testing /v1/find-country with IP not in database (99.99.99.99)${NC}"
curl -s "$BASE_URL/v1/find-country?ip=99.99.99.99" | jq .
echo ""

# Test /v1/find-country without IP parameter
echo -e "${YELLOW}7. Testing /v1/find-country without IP parameter${NC}"
curl -s "$BASE_URL/v1/find-country" | jq .
echo ""

# Test rate limiting
echo -e "${YELLOW}8. Testing rate limiting (sending multiple requests)${NC}"
for i in {1..12}; do
  http_code=$(curl -s -o /tmp/response_body.txt -w "%{http_code}" "$BASE_URL/v1/find-country?ip=1.0.0.100")
  
  if [ "$http_code" == "429" ]; then
    echo -e "${GREEN}Request $i: Rate limited (429)${NC}"
    cat /tmp/response_body.txt | jq .
    break
  else
    echo -e "Request $i: Success ($http_code)"
  fi
done
rm -f /tmp/response_body.txt
echo ""

echo -e "${BLUE}API testing complete!${NC}"
