#!/bin/bash
set -eu

REMOTE_USER="alby"
REMOTE_HOST="10.10.12.230"
REMOTE_DIR="~/hydra-gateway"

echo "🚀 Deploying Hydra Gateway to $REMOTE_HOST..."

# 1. Sync files (excluding git, etc)
echo "📂 Syncing files..."
rsync -avz \
    --exclude '.git' \
    --exclude 'tmp' \
    --exclude 'deploy.sh' \
    --exclude 'hydra-gateway' \
    -e "ssh -o StrictHostKeyChecking=no" \
    . $REMOTE_USER@$REMOTE_HOST:$REMOTE_DIR

# 2. Remote Build & Restart
echo "🔄 Rebuilding & Restarting Remote..."
ssh -o StrictHostKeyChecking=no $REMOTE_USER@$REMOTE_HOST "cd $REMOTE_DIR && docker compose down && docker compose up -d --build"

echo "✅ Deployment Complete!"
