#!/bin/bash

echo "🎮 Echo Defenders - Starting..."
echo ""
echo "📦 Building and starting Docker containers..."
docker-compose down
docker-compose up --build
