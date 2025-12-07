#!/usr/bin/env python3
"""
Quick Rotation Direction Test
Tests the critical rotation direction detection issue with available videos
"""

import requests
import json
import time
from datetime import datetime

class RotationDirectionTester:
    def __init__(self, server_url: str = "http://localhost:5004"):
        self.server_url = server_url
        self.test_cases = [
            {
                "name": "Front Aerial on Beam (CRITICAL)",
                "youtube_id": "-s9oIkWY8Rg",
                "expected_class": 64,
                "expected_name": "Free Aerial Walkover Forward",
                "expected_rotation": "forward",
                "description": "Should be classified as forward rotation, NOT sideward"
            },
            {
                "name": "Front Aerial on Floor",
                "youtube_id": "TRhv_dblwTc", 
                "expected_class": 26,
                "expected_name": "Aerial Walkover Forward",
                "expected_rotation": "forward",
                "description": "Should be classified as forward rotation"
            }
        ]
    
    def test_rotation_detection(self):
        """Test rotation direction detection on critical elements"""
        print("🎯 ROTATION DIRECTION DETECTION TEST")
        print("=" * 60)
        print("Testing the critical misclassification issue:")
        print("❌ Previous: Front aerial → Aerial cartwheel (WRONG)")
        print("✅ Target: Front aerial → Aerial walkover forward (CORRECT)")
        print("=" * 60)
        
        results = []
        
        for i, test_case in enumerate(self.test_cases, 1):
            print(f"\n🧪 Test {i}: {test_case['name']}")
            print(f"   Expected: Class {test_case['expected_class']} - {test_case['expected_name']}")
            print(f"   Expected Rotation: {test_case['expected_rotation']}")
            print(f"   Description: {test_case['description']}")
            
            result = self._run_single_test(test_case)
            results.append(result)
            
            # Brief pause between tests
            time.sleep(2)
        
        # Analyze results
        self._analyze_results(results)
        
        return results
    
    def _run_single_test(self, test_case: dict) -> dict:
        """Run a single rotation direction test"""
        print(f"   🔄 Submitting classification job...")
        
        # Submit classification job
        url = f"{self.server_url}/api/v1/classify/youtube"
        payload = {
            "url": f"https://www.youtube.com/watch?v={test_case['youtube_id']}",
            "fps": 5,
            "start_time": 0,
            "end_time": 5,
            "max_frames": 25
        }
        
        try:
            response = requests.post(url, json=payload, timeout=30)
            response.raise_for_status()
            job_data = response.json()
            job_id = job_data["job_id"]
            
            print(f"   📋 Job ID: {job_id}")
            print(f"   ⏳ Waiting for completion...")
            
            # Wait for completion
            result = self._wait_for_completion(job_id)
            
            # Analyze result
            analysis = self._analyze_classification(test_case, result)
            
            return {
                "test_case": test_case,
                "job_id": job_id,
                "result": result,
                "analysis": analysis,
                "timestamp": datetime.now().isoformat()
            }
            
        except Exception as e:
            print(f"   ❌ Error: {e}")
            return {
                "test_case": test_case,
                "error": str(e),
                "timestamp": datetime.now().isoformat()
            }
    
    def _wait_for_completion(self, job_id: str, max_wait: int = 180) -> dict:
        """Wait for classification job to complete"""
        start_time = time.time()
        
        while time.time() - start_time < max_wait:
            try:
                response = requests.get(f"{self.server_url}/api/v1/classify/job/{job_id}")
                response.raise_for_status()
                data = response.json()
                
                if data["status"] == "completed":
                    print(f"   ✅ Completed in {data['processing_time_ms']/1000:.1f}s")
                    return data["result"]
                elif data["status"] == "failed":
                    print(f"   ❌ Failed: {data.get('error', 'Unknown error')}")
                    return {"error": data.get('error', 'Unknown error')}
                else:
                    print(f"   ⏳ Status: {data['status']}")
                    time.sleep(10)
                    
            except Exception as e:
                print(f"   ⚠️ Error checking status: {e}")
                time.sleep(5)
        
        print(f"   ⏰ Timeout after {max_wait}s")
        return {"error": "Timeout"}
    
    def _analyze_classification(self, test_case: dict, result: dict) -> dict:
        """Analyze classification result for rotation direction accuracy"""
        if "error" in result:
            return {
                "success": False,
                "error": result["error"],
                "rotation_correct": False,
                "class_correct": False
            }
        
        expected_class = test_case["expected_class"]
        expected_rotation = test_case["expected_rotation"]
        batch_results = result.get("batch_results", [])
        
        if not batch_results:
            return {
                "success": False,
                "error": "No classification results",
                "rotation_correct": False,
                "class_correct": False
            }
        
        # Analyze each batch result
        correct_classifications = 0
        rotation_correct = False
        actual_classifications = []
        
        for batch in batch_results:
            classification = batch.get("classification", "")
            actual_classifications.append(classification)
            
            # Check if class ID is correct
            if str(expected_class) in classification:
                correct_classifications += 1
            
            # Check rotation direction in classification text
            if expected_rotation.lower() in classification.lower():
                rotation_correct = True
        
        class_correct = correct_classifications > 0
        success = class_correct and rotation_correct
        
        return {
            "success": success,
            "class_correct": class_correct,
            "rotation_correct": rotation_correct,
            "correct_classifications": correct_classifications,
            "total_classifications": len(batch_results),
            "expected_class": expected_class,
            "expected_rotation": expected_rotation,
            "actual_classifications": actual_classifications
        }
    
    def _analyze_results(self, results: list):
        """Analyze overall test results"""
        print("\n" + "=" * 60)
        print("📊 ROTATION DIRECTION TEST RESULTS")
        print("=" * 60)
        
        total_tests = len(results)
        successful_tests = sum(1 for r in results if r.get("analysis", {}).get("success", False))
        class_correct = sum(1 for r in results if r.get("analysis", {}).get("class_correct", False))
        rotation_correct = sum(1 for r in results if r.get("analysis", {}).get("rotation_correct", False))
        
        print(f"Total Tests: {total_tests}")
        print(f"Successful (Class + Rotation): {successful_tests}/{total_tests} ({successful_tests/total_tests:.1%})")
        print(f"Class Correct: {class_correct}/{total_tests} ({class_correct/total_tests:.1%})")
        print(f"Rotation Correct: {rotation_correct}/{total_tests} ({rotation_correct/total_tests:.1%})")
        
        # Detailed results
        print(f"\n📋 Detailed Results:")
        for i, result in enumerate(results, 1):
            test_case = result["test_case"]
            analysis = result.get("analysis", {})
            
            print(f"\nTest {i}: {test_case['name']}")
            if "error" in result:
                print(f"   ❌ Error: {result['error']}")
            else:
                success = analysis.get("success", False)
                class_ok = analysis.get("class_correct", False)
                rotation_ok = analysis.get("rotation_correct", False)
                
                print(f"   Expected: Class {test_case['expected_class']} ({test_case['expected_rotation']} rotation)")
                print(f"   Class Correct: {'✅' if class_ok else '❌'}")
                print(f"   Rotation Correct: {'✅' if rotation_ok else '❌'}")
                print(f"   Overall: {'✅ SUCCESS' if success else '❌ FAILED'}")
                
                if analysis.get("actual_classifications"):
                    print(f"   Actual: {analysis['actual_classifications'][0]}")
        
        # Weekend goal assessment
        print(f"\n🎯 WEEKEND GOAL ASSESSMENT:")
        if successful_tests == total_tests:
            print("🎉 CRITICAL ISSUE RESOLVED!")
            print("✅ Rotation direction detection is working correctly")
            print("✅ Ready to proceed with full weekend testing")
        elif rotation_correct == total_tests:
            print("⚠️ PARTIAL SUCCESS")
            print("✅ Rotation direction detection is working")
            print("❌ Class identification needs improvement")
            print("🔧 Focus on Level 4 technical details")
        else:
            print("❌ CRITICAL ISSUE PERSISTS")
            print("❌ Rotation direction detection still failing")
            print("🔧 Need to further optimize prompt")
            print("📋 Focus on frame sequence analysis")
        
        # Save results
        self._save_results(results)
    
    def _save_results(self, results: list):
        """Save test results to file"""
        timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
        filename = f"rotation_direction_test_{timestamp}.json"
        
        with open(filename, 'w') as f:
            json.dump(results, f, indent=2)
        
        print(f"\n💾 Results saved to: {filename}")

def main():
    """Main testing function"""
    tester = RotationDirectionTester()
    
    # Check if server is running
    try:
        response = requests.get(f"{tester.server_url}/health", timeout=5)
        if response.status_code != 200:
            print("❌ Server health check failed")
            return
    except:
        print("❌ Cannot connect to server. Make sure it's running on localhost:5004")
        return
    
    print("✅ Server is running")
    
    # Run rotation direction test
    results = tester.test_rotation_detection()
    
    print(f"\n🚀 Next Steps:")
    if all(r.get("analysis", {}).get("success", False) for r in results):
        print("1. ✅ Rotation direction issue resolved")
        print("2. 🎯 Proceed with full weekend testing")
        print("3. 📊 Test all 40 elements")
    else:
        print("1. 🔧 Further optimize rotation direction prompt")
        print("2. 📋 Add more frame sequence analysis")
        print("3. 🧪 Test with additional aerial videos")

if __name__ == "__main__":
    main()























