#!/bin/bash

echo "🧪 Simple Classification Service Test"
echo "======================================"
echo ""

BASE_URL="http://localhost:5004/api/v1"

# Test 1: Health Check
echo "📍 Test 1: Health Check"
curl -s http://localhost:5004/health | python3 -c "import sys, json; data = json.load(sys.stdin); print(f\"   Status: {data['status']}\"); print(f\"   Workers: {data['performance_config']['max_workers']}\"); print(f\"   Goroutines: {data['system_metrics']['active_goroutines']}\")"
echo ""

# Test 2: Get FineGym Classes Count
echo "📍 Test 2: FineGym Classes"
curl -s "$BASE_URL/classify/classes" | python3 -c "import sys, json; data = json.load(sys.stdin); print(f\"   Total Classes: {data['total_classes']}\"); classes = data['classes']; print(f\"   Sample: Class 70 = {classes.get('70', 'N/A')}\"); print(f\"   Sample: Class 31 = {classes.get('31', 'N/A')}\")"
echo ""

# Test 3: Get Initial Metrics
echo "📍 Test 3: Initial Metrics"
curl -s "$BASE_URL/classify/metrics" | python3 -c "import sys, json; data = json.load(sys.stdin); print(f\"   Worker Pool: {data['worker_pool_size']} workers\"); print(f\"   Queue Capacity: {data['queue_capacity']}\"); print(f\"   Total Jobs: {data['total_jobs']}\"); print(f\"   Completed: {data['completed']}, Failed: {data['failed']}\")"
echo ""

# Test 4: Test job submission endpoint (with demo data - will fail gracefully)
echo "📍 Test 4: Job Submission API Test"
echo "   Note: This tests the API structure with demo paths"
curl -s -X POST "$BASE_URL/classify/submit" \
  -H "Content-Type: application/json" \
  -d '{"frame_paths":["/tmp/demo_frame1.png", "/tmp/demo_frame2.png"]}' \
  | python3 -c "import sys, json; data = json.load(sys.stdin); print(f\"   Response: {json.dumps(data, indent=2)}\")"
echo ""

# Test 5: List all jobs
echo "📍 Test 5: List Jobs"
curl -s "$BASE_URL/classify/jobs" | python3 -c "import sys, json; data = json.load(sys.stdin); print(f\"   Total Jobs: {data['total_jobs']}\")"
echo ""

# Test 6: Check metrics again
echo "📍 Test 6: Final Metrics"
curl -s "$BASE_URL/classify/metrics" | python3 -c "import sys, json; data = json.load(sys.stdin); print(f\"   Queue Size: {data['queue_size']}/{data['queue_capacity']}\"); print(f\"   Total Jobs: {data['total_jobs']}\"); print(f\"   Status: Pending={data['pending']}, Processing={data['processing']}, Completed={data['completed']}, Failed={data['failed']}\")"
echo ""

echo "======================================"
echo "✅ All API endpoint tests completed!"
echo ""
echo "📝 To test with real frames:"
echo "   1. Place frames in /Users/eishahemchand/meshTest/frames_segment/"
echo "   2. Use the test_classification.go program"
echo "   3. Or use curl with absolute frame paths"

