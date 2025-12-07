#!/usr/bin/env python3
"""
CDN Test Script
Tests CDN functionality for the gymnastics server
"""

import os
import sys
import json
import time
import requests
from pathlib import Path

def test_cdn_configuration():
    """Test CDN configuration"""
    print("🌐 Testing CDN Configuration...")
    
    # Check environment variables
    cdn_provider = os.getenv('CDN_PROVIDER', 'none')
    cdn_enabled = os.getenv('CDN_ENABLED', 'false').lower() == 'true'
    
    print(f"CDN Provider: {cdn_provider}")
    print(f"CDN Enabled: {cdn_enabled}")
    
    if not cdn_enabled:
        print("⚠️ CDN is disabled")
        return False
    
    if cdn_provider == 'cloudflare':
        return test_cloudflare_config()
    elif cdn_provider == 'aws':
        return test_aws_config()
    else:
        print(f"❌ Unknown CDN provider: {cdn_provider}")
        return False

def test_cloudflare_config():
    """Test Cloudflare configuration"""
    print("☁️ Testing Cloudflare Configuration...")
    
    account_id = os.getenv('CDN_CLOUDFLARE_ACCOUNT_ID')
    api_token = os.getenv('CDN_CLOUDFLARE_API_TOKEN')
    zone_id = os.getenv('CDN_CLOUDFLARE_ZONE_ID')
    domain = os.getenv('CDN_CLOUDFLARE_DOMAIN')
    
    if not all([account_id, api_token, zone_id, domain]):
        print("❌ Missing Cloudflare configuration")
        print("Required: CDN_CLOUDFLARE_ACCOUNT_ID, CDN_CLOUDFLARE_API_TOKEN, CDN_CLOUDFLARE_ZONE_ID, CDN_CLOUDFLARE_DOMAIN")
        return False
    
    # Test API token
    headers = {
        'Authorization': f'Bearer {api_token}',
        'Content-Type': 'application/json'
    }
    
    try:
        response = requests.get('https://api.cloudflare.com/client/v4/user/tokens/verify', headers=headers)
        if response.status_code == 200:
            print("✅ Cloudflare API token is valid")
            return True
        else:
            print(f"❌ Cloudflare API token validation failed: {response.status_code}")
            return False
    except Exception as e:
        print(f"❌ Error testing Cloudflare API: {e}")
        return False

def test_aws_config():
    """Test AWS configuration"""
    print("☁️ Testing AWS Configuration...")
    
    distribution_id = os.getenv('CDN_AWS_DISTRIBUTION_ID')
    access_key = os.getenv('CDN_AWS_ACCESS_KEY')
    secret_key = os.getenv('CDN_AWS_SECRET_KEY')
    region = os.getenv('CDN_AWS_REGION')
    bucket_name = os.getenv('CDN_AWS_BUCKET_NAME')
    
    if not all([distribution_id, access_key, secret_key, region, bucket_name]):
        print("❌ Missing AWS configuration")
        print("Required: CDN_AWS_DISTRIBUTION_ID, CDN_AWS_ACCESS_KEY, CDN_AWS_SECRET_KEY, CDN_AWS_REGION, CDN_AWS_BUCKET_NAME")
        return False
    
    print("✅ AWS configuration present")
    print("⚠️ AWS API testing requires boto3 library")
    return True

def test_server_cdn_endpoints():
    """Test server CDN endpoints"""
    print("🔧 Testing Server CDN Endpoints...")
    
    base_url = "http://localhost:5004"
    
    try:
        # Test health endpoint
        response = requests.get(f"{base_url}/health", timeout=10)
        if response.status_code == 200:
            print("✅ Server health check passed")
        else:
            print(f"❌ Server health check failed: {response.status_code}")
            return False
        
        # Test cache stats
        response = requests.get(f"{base_url}/api/v1/cache/stats", timeout=10)
        if response.status_code == 200:
            stats = response.json()
            print("✅ Cache stats endpoint working")
            print(f"Cache size: {stats.get('cache_stats', {}).get('size_mb', 0):.2f} MB")
        else:
            print(f"❌ Cache stats endpoint failed: {response.status_code}")
            return False
        
        return True
        
    except Exception as e:
        print(f"❌ Error testing server endpoints: {e}")
        return False

def test_video_upload():
    """Test video upload to CDN"""
    print("📹 Testing Video Upload...")
    
    # Create a small test video file
    test_video_path = "test_video.mp4"
    if not os.path.exists(test_video_path):
        print("⚠️ No test video found. Creating dummy file...")
        with open(test_video_path, 'wb') as f:
            f.write(b'\x00' * 1024)  # 1KB dummy file
    
    try:
        with open(test_video_path, 'rb') as f:
            files = {'video': f}
            data = {
                'athlete_name': 'CDN Test',
                'event': 'Test Event',
                'autoAnalyze': 'false'
            }
            
            response = requests.post(
                "http://localhost:5004/api/v1/uploadVideo",
                files=files,
                data=data,
                timeout=30
            )
            
            if response.status_code == 200:
                print("✅ Video upload successful")
                result = response.json()
                if 'video_url' in result:
                    print(f"Video URL: {result['video_url']}")
                return True
            else:
                print(f"❌ Video upload failed: {response.status_code}")
                print(f"Response: {response.text}")
                return False
                
    except Exception as e:
        print(f"❌ Error testing video upload: {e}")
        return False
    finally:
        # Clean up test file
        if os.path.exists(test_video_path):
            os.remove(test_video_path)

def main():
    """Main test function"""
    print("🚀 CDN Test Suite")
    print("=================")
    
    # Load environment variables from .env file
    env_file = Path('.env')
    if env_file.exists():
        with open(env_file) as f:
            for line in f:
                if line.strip() and not line.startswith('#'):
                    key, value = line.strip().split('=', 1)
                    os.environ[key] = value
    
    tests = [
        ("CDN Configuration", test_cdn_configuration),
        ("Server Endpoints", test_server_cdn_endpoints),
        ("Video Upload", test_video_upload)
    ]
    
    results = []
    for test_name, test_func in tests:
        print(f"\n🧪 Running {test_name} Test...")
        try:
            result = test_func()
            results.append((test_name, result))
            if result:
                print(f"✅ {test_name} test passed")
            else:
                print(f"❌ {test_name} test failed")
        except Exception as e:
            print(f"❌ {test_name} test error: {e}")
            results.append((test_name, False))
    
    # Summary
    print("\n📊 Test Results Summary:")
    print("========================")
    passed = 0
    for test_name, result in results:
        status = "✅ PASS" if result else "❌ FAIL"
        print(f"{test_name}: {status}")
        if result:
            passed += 1
    
    print(f"\nOverall: {passed}/{len(results)} tests passed")
    
    if passed == len(results):
        print("🎉 All tests passed! CDN is working correctly.")
        return 0
    else:
        print("⚠️ Some tests failed. Check the configuration.")
        return 1

if __name__ == "__main__":
    # Check if we're being called from Go (no TTY)
    is_from_go = not sys.stdout.isatty()
    
    if is_from_go:
        # Return JSON result for Go
        try:
            result = main()
            print(json.dumps({
                "success": result == 0,
                "message": "CDN test completed",
                "timestamp": time.time()
            }))
        except Exception as e:
            print(json.dumps({
                "success": False,
                "error": str(e),
                "timestamp": time.time()
            }))
    else:
        # Run interactively
        sys.exit(main())












