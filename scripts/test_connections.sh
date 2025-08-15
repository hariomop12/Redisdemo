#!/bin/bash

# Set color variables
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${BLUE}🔍 Testing database connections...${NC}"

# Check if .env file exists
if [ ! -f .env ]; then
    echo -e "${YELLOW}⚠️ .env file not found! Make sure your environment variables are set.${NC}"
fi

# Test PostgreSQL connection
echo -e "\n${BLUE}=== PostgreSQL Connection Test ===${NC}"
go run ./scripts/postgres/test_postgres.go
POSTGRES_RESULT=$?

echo ""

# Test Redis connection
echo -e "${BLUE}=== Redis Connection Test ===${NC}"
go run ./scripts/redis/test_redis.go
REDIS_RESULT=$?

echo ""

# Show summary
echo -e "${BLUE}=== Connection Test Summary ===${NC}"
if [ $POSTGRES_RESULT -eq 0 ]; then
    echo -e "${GREEN}✅ PostgreSQL: Connection successful${NC}"
else
    echo -e "${RED}❌ PostgreSQL: Connection failed${NC}"
fi

if [ $REDIS_RESULT -eq 0 ]; then
    echo -e "${GREEN}✅ Redis: Connection successful${NC}"
else
    echo -e "${RED}❌ Redis: Connection failed${NC}"
fi

# Exit with error if any test failed
if [ $POSTGRES_RESULT -ne 0 ] || [ $REDIS_RESULT -ne 0 ]; then
    echo -e "\n${RED}❌ One or more connection tests failed. Please check your configuration.${NC}"
    exit 1
else
    echo -e "\n${GREEN}🎉 All connection tests passed successfully!${NC}"
    exit 0
fi
