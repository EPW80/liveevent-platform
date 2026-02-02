#!/bin/bash

# Health Check Script for all services
echo "Checking health of all services..."
echo ""

services=(
    "api-gateway:8080"
    "user:8081"
    "ticketing:8082"
    "payment:8083"
    "notification:8084"
    "analytics:8085"
)

all_healthy=true

for service in "${services[@]}"; do
    IFS=':' read -r name port <<< "$service"
    url="http://localhost:$port/health"

    if response=$(curl -s -f "$url" 2>/dev/null); then
        status=$(echo "$response" | grep -o '"status":"[^"]*"' | cut -d'"' -f4)
        if [ "$status" = "healthy" ]; then
            echo "✓ $name (port $port): HEALTHY"
        else
            echo "✗ $name (port $port): UNHEALTHY"
            all_healthy=false
        fi
    else
        echo "✗ $name (port $port): NOT RESPONDING"
        all_healthy=false
    fi
done

echo ""
if [ "$all_healthy" = true ]; then
    echo "All services are healthy!"
    exit 0
else
    echo "Some services are unhealthy or not responding"
    exit 1
fi
