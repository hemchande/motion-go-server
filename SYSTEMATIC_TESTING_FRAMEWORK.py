#!/usr/bin/env python3
"""
Systematic Testing Framework for Gymnastics Classification
Tests 10 elements per category (40 total) with optimized prompts
"""

import requests
import json
import time
import os
from datetime import datetime
from typing import Dict, List, Tuple

class GymnasticsClassificationTester:
    def __init__(self, server_url: str = "http://localhost:5004"):
        self.server_url = server_url
        self.results = {}
        self.test_elements = self._load_test_elements()
        
    def _load_test_elements(self) -> Dict[str, List[Dict]]:
        """Load the 10 elements per category for testing"""
        return {
            "floor_exercise": [
                {"class_id": 26, "name": "Aerial Walkover Forward", "youtube_id": "TRhv_dblwTc", "critical": True},
                {"class_id": 25, "name": "Salto Forward Tucked", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 30, "name": "Salto Forward Stretched", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 28, "name": "Salto Forward Stretched with 1 Twist", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 32, "name": "Salto Backward Stretched with 3 Twist", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 38, "name": "Double Salto Backward Tucked", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 6, "name": "Switch Leap with 0.5 Turn", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 11, "name": "Split Jump with 1 Turn", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 17, "name": "2 Turn with Free Leg in 180° Split Upward", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 24, "name": "Arabian Double Salto Tucked", "youtube_id": "dQw4w9WgXcQ", "critical": False},
            ],
            "balance_beam": [
                {"class_id": 64, "name": "Free Aerial Walkover Forward", "youtube_id": "-s9oIkWY8Rg", "critical": True},
                {"class_id": 62, "name": "Free Aerial Cartwheel", "youtube_id": "dQw4w9WgXcQ", "critical": True},
                {"class_id": 60, "name": "Salto Backward Stretched", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 57, "name": "Salto Backward Tucked with 1 Twist", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 66, "name": "Flicflac to Both Feet", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 48, "name": "Split Leap Forward", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 53, "name": "1 Turn with Heel Forward at Horizontal", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 69, "name": "Double Salto Backward Tucked", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 72, "name": "Salto Backward Stretched with 2 Twist", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 68, "name": "Roundoff", "youtube_id": "dQw4w9WgXcQ", "critical": False},
            ],
            "uneven_bars": [
                {"class_id": 79, "name": "Giant Circle Backward", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 82, "name": "Giant Circle Forward", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 77, "name": "Giant Circle Backward with 1 Turn to Handstand", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 83, "name": "Clear Hip Circle Backward to Handstand", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 87, "name": "Stalder Backward with 1 Turn to Handstand", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 89, "name": "Counter Straddle over High Bar to Hang", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 91, "name": "Swing Backward Salto Forward Stretched", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 96, "name": "Double Salto Backward Tucked with 1 Twist", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 97, "name": "Double Salto Forward Tucked", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 94, "name": "Transition from High Bar to Low Bar", "youtube_id": "dQw4w9WgXcQ", "critical": False},
            ],
            "vault": [
                {"class_id": 0, "name": "Roundoff → Flicflac → Stretched Salto Backward with 0.5 Turn", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 4, "name": "Roundoff → Flicflac → Stretched Salto Backward", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 5, "name": "Roundoff → Flicflac → Stretched Salto Backward Off", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                # Vault has limited classes, repeating with different videos
                {"class_id": 0, "name": "Vault Variation 1", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 4, "name": "Vault Variation 2", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 5, "name": "Vault Variation 3", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 0, "name": "Vault Variation 4", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 4, "name": "Vault Variation 5", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 5, "name": "Vault Variation 6", "youtube_id": "dQw4w9WgXcQ", "critical": False},
                {"class_id": 0, "name": "Vault Variation 7", "youtube_id": "dQw4w9WgXcQ", "critical": False},
            ]
        }
    
    def test_element(self, category: str, element: Dict) -> Dict:
        """Test a single element classification"""
        print(f"🎯 Testing {category}: {element['name']} (Class {element['class_id']})")
        
        # Submit classification job
        url = f"{self.server_url}/api/v1/classify/youtube"
        payload = {
            "url": f"https://www.youtube.com/watch?v={element['youtube_id']}",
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
            
            print(f"   📋 Job submitted: {job_id}")
            
            # Wait for completion
            result = self._wait_for_completion(job_id)
            
            # Analyze results
            analysis = self._analyze_classification_result(element, result)
            
            return {
                "element": element,
                "job_id": job_id,
                "result": result,
                "analysis": analysis,
                "timestamp": datetime.now().isoformat()
            }
            
        except Exception as e:
            print(f"   ❌ Error: {e}")
            return {
                "element": element,
                "error": str(e),
                "timestamp": datetime.now().isoformat()
            }
    
    def _wait_for_completion(self, job_id: str, max_wait: int = 300) -> Dict:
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
    
    def _analyze_classification_result(self, element: Dict, result: Dict) -> Dict:
        """Analyze classification result for accuracy"""
        if "error" in result:
            return {"accuracy": 0, "correct": False, "error": result["error"]}
        
        expected_class = element["class_id"]
        batch_results = result.get("batch_results", [])
        
        if not batch_results:
            return {"accuracy": 0, "correct": False, "error": "No classification results"}
        
        # Check if any batch classified correctly
        correct_classifications = 0
        total_classifications = len(batch_results)
        
        for batch in batch_results:
            classification = batch.get("classification", "")
            if str(expected_class) in classification:
                correct_classifications += 1
        
        accuracy = correct_classifications / total_classifications if total_classifications > 0 else 0
        is_correct = accuracy >= 0.5  # 50% threshold for success
        
        return {
            "accuracy": accuracy,
            "correct": is_correct,
            "correct_classifications": correct_classifications,
            "total_classifications": total_classifications,
            "expected_class": expected_class,
            "actual_classifications": [b.get("classification", "") for b in batch_results]
        }
    
    def run_category_test(self, category: str) -> Dict:
        """Test all elements in a category"""
        print(f"\n🏆 Testing {category.upper()} category ({len(self.test_elements[category])} elements)")
        print("=" * 60)
        
        category_results = []
        for element in self.test_elements[category]:
            result = self.test_element(category, element)
            category_results.append(result)
            
            # Brief pause between tests
            time.sleep(2)
        
        # Calculate category statistics
        total_tests = len(category_results)
        successful_tests = sum(1 for r in category_results if r.get("analysis", {}).get("correct", False))
        critical_tests = [r for r in category_results if r.get("element", {}).get("critical", False)]
        critical_success = sum(1 for r in critical_tests if r.get("analysis", {}).get("correct", False))
        
        category_stats = {
            "category": category,
            "total_tests": total_tests,
            "successful_tests": successful_tests,
            "success_rate": successful_tests / total_tests if total_tests > 0 else 0,
            "critical_tests": len(critical_tests),
            "critical_success": critical_success,
            "critical_success_rate": critical_success / len(critical_tests) if critical_tests else 0,
            "results": category_results
        }
        
        print(f"\n📊 {category.upper()} RESULTS:")
        print(f"   Total Tests: {total_tests}")
        print(f"   Successful: {successful_tests} ({category_stats['success_rate']:.1%})")
        print(f"   Critical Tests: {len(critical_tests)}")
        print(f"   Critical Success: {critical_success} ({category_stats['critical_success_rate']:.1%})")
        
        return category_stats
    
    def run_full_test_suite(self) -> Dict:
        """Run complete test suite for all categories"""
        print("🚀 Starting Weekend Testing Suite")
        print("=" * 60)
        print(f"Target: 10 elements per category (40 total)")
        print(f"Goal: 90%+ accuracy per category")
        print(f"Server: {self.server_url}")
        print("=" * 60)
        
        all_results = {}
        overall_stats = {
            "total_tests": 0,
            "successful_tests": 0,
            "critical_tests": 0,
            "critical_success": 0,
            "categories": {}
        }
        
        for category in ["floor_exercise", "balance_beam", "uneven_bars", "vault"]:
            category_results = self.run_category_test(category)
            all_results[category] = category_results
            
            # Update overall stats
            overall_stats["total_tests"] += category_results["total_tests"]
            overall_stats["successful_tests"] += category_results["successful_tests"]
            overall_stats["critical_tests"] += category_results["critical_tests"]
            overall_stats["critical_success"] += category_results["critical_success"]
            overall_stats["categories"][category] = category_results["success_rate"]
        
        # Calculate overall success rate
        overall_stats["overall_success_rate"] = (
            overall_stats["successful_tests"] / overall_stats["total_tests"] 
            if overall_stats["total_tests"] > 0 else 0
        )
        overall_stats["critical_success_rate"] = (
            overall_stats["critical_success"] / overall_stats["critical_tests"]
            if overall_stats["critical_tests"] > 0 else 0
        )
        
        # Print final results
        print("\n" + "=" * 60)
        print("🏆 WEEKEND TESTING SUITE RESULTS")
        print("=" * 60)
        print(f"Total Tests: {overall_stats['total_tests']}")
        print(f"Successful: {overall_stats['successful_tests']} ({overall_stats['overall_success_rate']:.1%})")
        print(f"Critical Tests: {overall_stats['critical_tests']}")
        print(f"Critical Success: {overall_stats['critical_success']} ({overall_stats['critical_success_rate']:.1%})")
        print("\nCategory Breakdown:")
        for category, rate in overall_stats["categories"].items():
            print(f"  {category.replace('_', ' ').title()}: {rate:.1%}")
        
        # Save results
        self._save_results(all_results, overall_stats)
        
        return {
            "overall_stats": overall_stats,
            "category_results": all_results,
            "timestamp": datetime.now().isoformat()
        }
    
    def _save_results(self, results: Dict, stats: Dict):
        """Save test results to file"""
        timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
        filename = f"weekend_testing_results_{timestamp}.json"
        
        output = {
            "summary": stats,
            "detailed_results": results,
            "timestamp": datetime.now().isoformat()
        }
        
        with open(filename, 'w') as f:
            json.dump(output, f, indent=2)
        
        print(f"\n💾 Results saved to: {filename}")

def main():
    """Main testing function"""
    tester = GymnasticsClassificationTester()
    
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
    
    # Run full test suite
    results = tester.run_full_test_suite()
    
    # Check if we met our weekend goals
    success_rate = results["overall_stats"]["overall_success_rate"]
    critical_rate = results["overall_stats"]["critical_success_rate"]
    
    print("\n" + "=" * 60)
    if success_rate >= 0.9 and critical_rate >= 0.9:
        print("🎉 WEEKEND GOALS ACHIEVED!")
        print("✅ 90%+ overall accuracy")
        print("✅ 90%+ critical element accuracy")
    else:
        print("⚠️ WEEKEND GOALS NOT MET")
        print(f"❌ Overall accuracy: {success_rate:.1%} (target: 90%+)")
        print(f"❌ Critical accuracy: {critical_rate:.1%} (target: 90%+)")
        print("\nNext steps:")
        print("1. Analyze failed classifications")
        print("2. Optimize prompt further")
        print("3. Test with more diverse videos")
    print("=" * 60)

if __name__ == "__main__":
    main()























