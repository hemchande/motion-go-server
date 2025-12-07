#!/bin/bash

# CDN Setup Script
# This script helps you configure CDN for your gymnastics server

set -e

echo "🌐 CDN Setup for Gymnastics Server"
echo "=================================="

# Check if .env file exists
if [ ! -f .env ]; then
    echo "❌ .env file not found. Please run ./setup-deployment.sh first"
    exit 1
fi

echo "📋 Choose CDN Provider:"
echo "1) Cloudflare (Free, Recommended)"
echo "2) AWS CloudFront (Paid, Advanced)"
echo "3) Skip CDN setup"
read -p "Enter choice (1-3): " choice

case $choice in
    1)
        echo "☁️ Setting up Cloudflare CDN..."
        echo ""
        echo "📝 You need to get these from Cloudflare Dashboard:"
        echo "   1. Account ID (right sidebar)"
        echo "   2. API Token (My Profile → API Tokens)"
        echo "   3. Zone ID (domain overview)"
        echo "   4. Domain name"
        echo ""
        
        read -p "Enter Cloudflare Account ID: " account_id
        read -p "Enter Cloudflare API Token: " api_token
        read -p "Enter Cloudflare Zone ID: " zone_id
        read -p "Enter your domain (e.g., yourdomain.com): " domain
        
        # Update .env file
        sed -i.bak 's/CDN_PROVIDER=.*/CDN_PROVIDER=cloudflare/' .env
        sed -i.bak 's/CDN_ENABLED=.*/CDN_ENABLED=true/' .env
        sed -i.bak 's/CDN_CLOUDFLARE_ACCOUNT_ID=.*/CDN_CLOUDFLARE_ACCOUNT_ID='"$account_id"'/' .env
        sed -i.bak 's/CDN_CLOUDFLARE_API_TOKEN=.*/CDN_CLOUDFLARE_API_TOKEN='"$api_token"'/' .env
        sed -i.bak 's/CDN_CLOUDFLARE_ZONE_ID=.*/CDN_CLOUDFLARE_ZONE_ID='"$zone_id"'/' .env
        sed -i.bak 's/CDN_CLOUDFLARE_DOMAIN=.*/CDN_CLOUDFLARE_DOMAIN='"$domain"'/' .env
        
        echo "✅ Cloudflare CDN configured!"
        ;;
    2)
        echo "☁️ Setting up AWS CloudFront CDN..."
        echo ""
        echo "📝 You need to get these from AWS Console:"
        echo "   1. Distribution ID (CloudFront console)"
        echo "   2. Access Key (IAM → Users → Security Credentials)"
        echo "   3. Secret Key (IAM → Users → Security Credentials)"
        echo "   4. Region (e.g., us-east-1)"
        echo "   5. S3 Bucket Name"
        echo ""
        
        read -p "Enter AWS Distribution ID: " distribution_id
        read -p "Enter AWS Access Key: " access_key
        read -p "Enter AWS Secret Key: " secret_key
        read -p "Enter AWS Region (e.g., us-east-1): " region
        read -p "Enter S3 Bucket Name: " bucket_name
        
        # Update .env file
        sed -i.bak 's/CDN_PROVIDER=.*/CDN_PROVIDER=aws/' .env
        sed -i.bak 's/CDN_ENABLED=.*/CDN_ENABLED=true/' .env
        sed -i.bak 's/CDN_AWS_DISTRIBUTION_ID=.*/CDN_AWS_DISTRIBUTION_ID='"$distribution_id"'/' .env
        sed -i.bak 's/CDN_AWS_ACCESS_KEY=.*/CDN_AWS_ACCESS_KEY='"$access_key"'/' .env
        sed -i.bak 's/CDN_AWS_SECRET_KEY=.*/CDN_AWS_SECRET_KEY='"$secret_key"'/' .env
        sed -i.bak 's/CDN_AWS_REGION=.*/CDN_AWS_REGION='"$region"'/' .env
        sed -i.bak 's/CDN_AWS_BUCKET_NAME=.*/CDN_AWS_BUCKET_NAME='"$bucket_name"'/' .env
        
        echo "✅ AWS CloudFront CDN configured!"
        ;;
    3)
        echo "⏭️ Skipping CDN setup"
        sed -i.bak 's/CDN_ENABLED=.*/CDN_ENABLED=false/' .env
        ;;
    *)
        echo "❌ Invalid choice"
        exit 1
        ;;
esac

# Clean up backup files
rm -f .env.bak

echo ""
echo "🔧 CDN Configuration Summary:"
echo "============================="
echo "CDN Provider: $(grep CDN_PROVIDER .env | cut -d'=' -f2)"
echo "CDN Enabled: $(grep CDN_ENABLED .env | cut -d'=' -f2)"

if [ "$(grep CDN_ENABLED .env | cut -d'=' -f2)" = "true" ]; then
    echo "CDN Domain: $(grep CDN_.*_DOMAIN .env | cut -d'=' -f2)"
    echo ""
    echo "🚀 Next Steps:"
    echo "1. Restart your server: ./bin/gymnastics-server"
    echo "2. Test CDN upload:"
    echo "   curl -X POST http://localhost:5004/api/v1/uploadVideo \\"
    echo "     -F \"video=@test.mp4\" \\"
    echo "     -F \"athlete_name=Test\""
    echo "3. Monitor performance:"
    echo "   curl http://localhost:5004/api/v1/cache/stats"
else
    echo ""
    echo "ℹ️ CDN is disabled. Videos will be served from local cache only."
    echo "To enable CDN later, run this script again."
fi

echo ""
echo "✅ CDN setup complete!"
echo "📖 See CDN_SETUP_GUIDE.md for detailed instructions."












