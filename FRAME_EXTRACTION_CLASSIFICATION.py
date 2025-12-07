#!/usr/bin/env python3
"""
Frame Extraction and Classification Script
Extracts frames from different time spans and runs Tree of Thought classification
"""

import requests
import json
import time
import os
import subprocess
from datetime import datetime
from typing import List, Dict, Tuple
import cv2
import numpy as np

class FrameExtractionClassifier:
    def __init__(self, server_url: str = "http://localhost:5004"):
        self.server_url = server_url
        self.results = {}
        
    def extract_frames_from_video(self, video_path: str, output_dir: str, 
                                 time_spans: List[Tuple[float, float]], fps: int = 10) -> List[str]:
        """Extract frames from video at different time spans"""
        print(f"🎬 Extracting frames from {video_path}")
        print(f"📁 Output directory: {output_dir}")
        
        # Create output directory
        os.makedirs(output_dir, exist_ok=True)
        
        frame_paths = []
        
        for i, (start_time, end_time) in enumerate(time_spans):
            print(f"\n⏱️ Time span {i+1}: {start_time}s - {end_time}s")
            
            # Calculate frame count for this span
            duration = end_time - start_time
            frame_count = int(duration * fps)
            
            # Create subdirectory for this time span
            span_dir = os.path.join(output_dir, f"span_{i+1}_{start_time}s_{end_time}s")
            os.makedirs(span_dir, exist_ok=True)
            
            # Extract frames using ffmpeg
            frame_pattern = os.path.join(span_dir, "frame_%04d.jpg")
            
            cmd = [
                "ffmpeg", "-y",  # -y to overwrite output files
                "-i", video_path,
                "-ss", str(start_time),  # Start time
                "-t", str(duration),     # Duration
                "-vf", f"fps={fps}",     # Frame rate
                "-q:v", "2",             # High quality
                frame_pattern
            ]
            
            try:
                result = subprocess.run(cmd, capture_output=True, text=True, timeout=30)
                if result.returncode == 0:
                    # Get list of extracted frames
                    span_frames = []
                    for j in range(frame_count):
                        frame_path = os.path.join(span_dir, f"frame_{j+1:04d}.jpg")
                        if os.path.exists(frame_path):
                            span_frames.append(frame_path)
                    
                    frame_paths.extend(span_frames)
                    print(f"   ✅ Extracted {len(span_frames)} frames")
                else:
                    print(f"   ❌ FFmpeg error: {result.stderr}")
                    
            except subprocess.TimeoutExpired:
                print(f"   ⏰ FFmpeg timeout for span {i+1}")
            except Exception as e:
                print(f"   ❌ Error extracting span {i+1}: {e}")
        
        print(f"\n📊 Total frames extracted: {len(frame_paths)}")
        return frame_paths
    
    def classify_frames(self, frame_paths: List[str], batch_size: int = 10) -> Dict:
        """Classify extracted frames using Tree of Thought"""
        print(f"\n🧠 Running Tree of Thought classification on {len(frame_paths)} frames")
        
        # Submit classification job
        url = f"{self.server_url}/api/v1/classify/frames"
        payload = {
            "frame_paths": frame_paths,
            "batch_size": batch_size
        }
        
        try:
            print("📋 Submitting classification job...")
            response = requests.post(url, json=payload, timeout=30)
            response.raise_for_status()
            
            job_data = response.json()
            job_id = job_data["job_id"]
            print(f"✅ Job submitted: {job_id}")
            
            # Wait for completion
            result = self._wait_for_completion(job_id)
            return result
            
        except Exception as e:
            print(f"❌ Classification error: {e}")
            return {"error": str(e)}
    
    def _wait_for_completion(self, job_id: str, max_wait: int = 300) -> Dict:
        """Wait for classification job to complete"""
        start_time = time.time()
        
        while time.time() - start_time < max_wait:
            try:
                response = requests.get(f"{self.server_url}/api/v1/classify/job/{job_id}")
                response.raise_for_status()
                data = response.json()
                
                if data["status"] == "completed":
                    print(f"✅ Classification completed in {data['processing_time_ms']/1000:.1f}s")
                    return data["result"]
                elif data["status"] == "failed":
                    print(f"❌ Classification failed: {data.get('error', 'Unknown error')}")
                    return {"error": data.get('error', 'Unknown error')}
                else:
                    print(f"⏳ Status: {data['status']}")
                    time.sleep(10)
                    
            except Exception as e:
                print(f"⚠️ Error checking status: {e}")
                time.sleep(5)
        
        print(f"⏰ Timeout after {max_wait}s")
        return {"error": "Timeout"}
    
    def analyze_classification_results(self, result: Dict, time_spans: List[Tuple[float, float]]) -> Dict:
        """Analyze classification results by time span"""
        if "error" in result:
            return {"error": result["error"]}
        
        analysis = {
            "total_frames": result.get("total_frames", 0),
            "batch_count": result.get("batch_count", 0),
            "time_span_analysis": [],
            "element_summary": {},
            "temporal_consistency": {}
        }
        
        batch_results = result.get("batch_results", [])
        frame_mappings = result.get("frame_mappings", {})
        
        # Analyze each time span
        frame_idx = 0
        for i, (start_time, end_time) in enumerate(time_spans):
            span_duration = end_time - start_time
            expected_frames = int(span_duration * 10)  # Assuming 10fps
            
            span_frames = []
            span_classifications = []
            
            # Get frames for this span
            for j in range(expected_frames):
                frame_key = str(frame_idx + j)
                if frame_key in frame_mappings:
                    classification = frame_mappings[frame_key]
                    span_frames.append(frame_idx + j)
                    span_classifications.append(classification)
            
            # Analyze span
            unique_elements = list(set(span_classifications))
            element_counts = {}
            for elem in span_classifications:
                element_counts[elem] = element_counts.get(elem, 0) + 1
            
            span_analysis = {
                "time_span": f"{start_time}s-{end_time}s",
                "frame_count": len(span_frames),
                "unique_elements": len(unique_elements),
                "elements": unique_elements,
                "element_counts": element_counts,
                "dominant_element": max(element_counts.items(), key=lambda x: x[1])[0] if element_counts else "none"
            }
            
            analysis["time_span_analysis"].append(span_analysis)
            
            # Update element summary
            for elem in unique_elements:
                if elem not in analysis["element_summary"]:
                    analysis["element_summary"][elem] = 0
                analysis["element_summary"][elem] += 1
            
            frame_idx += expected_frames
        
        return analysis
    
    def create_visualization(self, analysis: Dict, output_dir: str):
        """Create visualization of classification results"""
        print(f"\n📊 Creating visualization in {output_dir}")
        
        # Create summary report
        report_path = os.path.join(output_dir, "classification_report.md")
        
        with open(report_path, 'w') as f:
            f.write("# Tree of Thought Classification Report\n\n")
            f.write(f"**Generated**: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n\n")
            
            f.write("## Summary\n\n")
            f.write(f"- **Total Frames**: {analysis.get('total_frames', 0)}\n")
            f.write(f"- **Batch Count**: {analysis.get('batch_count', 0)}\n")
            f.write(f"- **Unique Elements**: {len(analysis.get('element_summary', {}))}\n\n")
            
            f.write("## Time Span Analysis\n\n")
            for span in analysis.get("time_span_analysis", []):
                f.write(f"### {span['time_span']}\n")
                f.write(f"- **Frames**: {span['frame_count']}\n")
                f.write(f"- **Elements**: {span['unique_elements']}\n")
                f.write(f"- **Dominant**: {span['dominant_element']}\n")
                f.write(f"- **All Elements**: {', '.join(span['elements'])}\n\n")
            
            f.write("## Element Summary\n\n")
            for element, count in analysis.get("element_summary", {}).items():
                f.write(f"- **{element}**: {count} occurrences\n")
        
        print(f"✅ Report saved to: {report_path}")
    
    def run_complete_analysis(self, video_path: str, time_spans: List[Tuple[float, float]], 
                            output_dir: str = None) -> Dict:
        """Run complete frame extraction and classification analysis"""
        if output_dir is None:
            timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
            output_dir = f"frame_analysis_{timestamp}"
        
        print("🚀 Starting Complete Frame Extraction and Classification Analysis")
        print("=" * 70)
        print(f"Video: {video_path}")
        print(f"Time Spans: {time_spans}")
        print(f"Output: {output_dir}")
        print("=" * 70)
        
        # Step 1: Extract frames
        frame_paths = self.extract_frames_from_video(video_path, output_dir, time_spans)
        
        if not frame_paths:
            print("❌ No frames extracted. Exiting.")
            return {"error": "No frames extracted"}
        
        # Step 2: Classify frames
        classification_result = self.classify_frames(frame_paths)
        
        if "error" in classification_result:
            print(f"❌ Classification failed: {classification_result['error']}")
            return classification_result
        
        # Step 3: Analyze results
        analysis = self.analyze_classification_results(classification_result, time_spans)
        
        # Step 4: Create visualization
        self.create_visualization(analysis, output_dir)
        
        # Step 5: Save complete results
        results = {
            "video_path": video_path,
            "time_spans": time_spans,
            "frame_count": len(frame_paths),
            "classification_result": classification_result,
            "analysis": analysis,
            "timestamp": datetime.now().isoformat()
        }
        
        results_path = os.path.join(output_dir, "complete_results.json")
        with open(results_path, 'w') as f:
            json.dump(results, f, indent=2)
        
        print(f"\n✅ Complete analysis saved to: {output_dir}")
        print(f"📊 Results: {results_path}")
        
        return results

def main():
    """Main function for frame extraction and classification"""
    
    # Initialize classifier
    classifier = FrameExtractionClassifier()
    
    # Check server status
    try:
        response = requests.get(f"{classifier.server_url}/health", timeout=5)
        if response.status_code != 200:
            print("❌ Server health check failed")
            return
    except:
        print("❌ Cannot connect to server. Make sure it's running on localhost:5004")
        return
    
    print("✅ Server is running")
    
    # Define time spans for analysis (in seconds)
    time_spans = [
        (0, 3),      # First 3 seconds
        (3, 6),      # Next 3 seconds  
        (6, 9),      # Next 3 seconds
        (9, 12),     # Next 3 seconds
        (12, 15),    # Next 3 seconds
    ]
    
    # For YouTube video, we'll use the server's YouTube processing
    youtube_id = "s9oIkWY8Rg"
    print(f"\n🎬 Processing YouTube video: {youtube_id}")
    
    # Submit YouTube classification job
    url = f"{classifier.server_url}/api/v1/classify/youtube"
    payload = {
        "url": f"https://www.youtube.com/watch?v={youtube_id}",
        "fps": 10,
        "start_time": 0,
        "end_time": 15,
        "max_frames": 150
    }
    
    try:
        print("📋 Submitting YouTube classification job...")
        response = requests.post(url, json=payload, timeout=30)
        response.raise_for_status()
        
        job_data = response.json()
        job_id = job_data["job_id"]
        print(f"✅ Job submitted: {job_id}")
        print(f"📊 Frames: {job_data.get('frame_count', 'unknown')}")
        
        # Wait for completion
        print("⏳ Waiting for classification...")
        result = classifier._wait_for_completion(job_id)
        
        if "error" in result:
            print(f"❌ Classification failed: {result['error']}")
            return
        
        # Analyze results
        print("\n📊 Analyzing results...")
        analysis = classifier.analyze_classification_results(result, time_spans)
        
        # Create output directory
        timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
        output_dir = f"youtube_analysis_{youtube_id}_{timestamp}"
        os.makedirs(output_dir, exist_ok=True)
        
        # Create visualization
        classifier.create_visualization(analysis, output_dir)
        
        # Save complete results
        complete_results = {
            "youtube_id": youtube_id,
            "time_spans": time_spans,
            "classification_result": result,
            "analysis": analysis,
            "timestamp": datetime.now().isoformat()
        }
        
        results_path = os.path.join(output_dir, "complete_results.json")
        with open(results_path, 'w') as f:
            json.dump(complete_results, f, indent=2)
        
        print(f"\n✅ Analysis complete!")
        print(f"📁 Output directory: {output_dir}")
        print(f"📊 Results: {results_path}")
        
        # Print summary
        print(f"\n📋 SUMMARY:")
        print(f"   Total Frames: {analysis.get('total_frames', 0)}")
        print(f"   Unique Elements: {len(analysis.get('element_summary', {}))}")
        print(f"   Elements Found: {', '.join(analysis.get('element_summary', {}).keys())}")
        
    except Exception as e:
        print(f"❌ Error: {e}")

if __name__ == "__main__":
    main()























