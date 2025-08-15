#!/bin/bash

# Set color variables
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo -e "${BLUE}🚀 Starting local development environment...${NC}"

# Check if docker-compose is installed
if ! command -v docker-compose &> /dev/null; then
    echo -e "${RED}❌ docker-compose is not installed. Please install it first.${NC}"
    exit 1
fi

# Check if .env file exists
if [ ! -f .env ]; then
    echo -e "${YELLOW}⚠️ .env file not found${NC}"
    
    # Check if .env.example exists
    if [ -f .env.example ]; then
        echo -e "${BLUE}📝 Creating .env file from .env.example...${NC}"
        cp .env.example .env
        echo -e "${GREEN}✅ .env file created successfully!${NC}"
    else
        echo -e "${YELLOW}⚠️ Using default environment configuration${NC}"
        cat > .env << EOF
PORT=8080
ENVIRONMENT=development
DATABASE_URL=postgres://user:password@localhost:5432/backend_db?sslmode=disable
REDIS_URL=redis://localhost:6379
JWT_SECRET=local-development-secret
JWT_EXPIRY_HOURS=24
EOF
        echo -e "${GREEN}✅ Default .env file created!${NC}"
    fi
fi

# Build and start services with docker-compose
echo -e "${BLUE}🐳 Starting Docker services...${NC}"
docker-compose up -d

# Wait for services to be ready
echo -e "${BLUE}⏳ Waiting for services to be ready...${NC}"
sleep 5

# Run database migrations
echo -e "${BLUE}🔄 Running database migrations...${NC}"
if command -v dbmate &> /dev/null; then
    DATABASE_URL=$(grep DATABASE_URL .env | cut -d '=' -f2-)
    dbmate -u "$DATABASE_URL" up
    if [ $? -eq 0 ]; then
        echo -e "${GREEN}✅ Database migrations completed successfully!${NC}"
    else
        echo -e "${RED}❌ Database migration failed!${NC}"
    fi
else
    echo -e "${YELLOW}⚠️ dbmate not installed, skipping migrations${NC}"
    echo -e "${YELLOW}⚠️ Install with: go install github.com/amacneil/dbmate@latest${NC}"
fi

# Check if application is running
echo -e "${BLUE}🔍 Checking if application is running...${NC}"
if curl -s http://localhost:8080/health > /dev/null; then
    echo -e "${GREEN}✅ Application is running! Access it at http://localhost:8080${NC}"
else
    echo -e "${YELLOW}⚠️ Application might not be running yet. Check logs with: docker-compose logs -f app${NC}"
fi

echo -e "${GREEN}🎉 Local environment setup complete!${NC}"
echo -e "${BLUE}📋 Available endpoints:${NC}"
echo -e "   🔹 Health check: http://localhost:8080/health"
echo -e "   🔹 API documentation: http://localhost:8080/docs"
echo -e "${YELLOW}💡 To stop the application, run: docker-compose down${NC}"