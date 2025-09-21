#!/bin/bash

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${YELLOW}=== Wallet Service Tester ===${NC}"

# Generate a new UUID for testing
UUID=$(uuidgen)
echo -e "${GREEN}Testing wallet: ${UUID}${NC}"

echo -e "\n${YELLOW}1. Testing balance check (should create wallet)...${NC}"
curl -s http://localhost:8080/api/v1/wallets/$UUID | jq .

echo -e "\n${YELLOW}2. Depositing 1500...${NC}"
curl -s -X POST http://localhost:8080/api/v1/wallet \
  -H "Content-Type: application/json" \
  -d '{
    "walletId": "'$UUID'",
    "operationType": "DEPOSIT",
    "amount": 1500
  }' | jq .

echo -e "\n${YELLOW}3. Checking balance after deposit...${NC}"
curl -s http://localhost:8080/api/v1/wallets/$UUID | jq .

echo -e "\n${YELLOW}4. Withdrawing 500...${NC}"
curl -s -X POST http://localhost:8080/api/v1/wallet \
  -H "Content-Type: application/json" \
  -d '{
    "walletId": "'$UUID'",
    "operationType": "WITHDRAW",
    "amount": 500
  }' | jq .

echo -e "\n${YELLOW}5. Final balance check...${NC}"
curl -s http://localhost:8080/api/v1/wallets/$UUID | jq .

echo -e "\n${YELLOW}6. Testing insufficient funds...${NC}"
curl -s -X POST http://localhost:8080/api/v1/wallet \
  -H "Content-Type: application/json" \
  -d '{
    "walletId": "'$UUID'",
    "operationType": "WITHDRAW",
    "amount": 2000
  }' | jq .

echo -e "\n${GREEN}=== Test completed ===${NC}"