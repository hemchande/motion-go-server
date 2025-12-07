#!/usr/bin/env python3
"""
Local Video Analysis Script
Analyzes local videos with frame extraction and classification
Works around API quota limitations by using available local videos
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

class LocalVideoAnalyzer:
    def __init__(self, server_url: str = "http://localhost:5004"):
        self.server_url = server_url
        self.results = {}
        
    def find_local_videos(self, base_dir: str = "/Users/eishahemchand/meshTest") -> List[str]:
        """Find all local video files"""
        print(f"🔍 Searching for local videos in {base_dir}")
        
        video_extensions = ['.mp4', '.avi', '.mov', '.mkv', '.webm']
        video_files = []
        
        for root, dirs, files in os.walk(base_dir):
            for file in files:
                if any(file.lower().endswith(ext) for ext in video_extensions):
                    video_path = os.path.join(root, file)
                    video_files.append(video_path)
        
        print(f"📹 Found {len(video_files)} video files")
        return video_files
    
    def extract_frames_from_video(self, video_path: str, output_dir: str, 
                                 time_spans: List[Tuple[float, float]], fps: int = 5) -> List[str]:
        """Extract frames from local video at different time spans"""
        print(f"\n🎬 Extracting frames from {os.path.basename(video_path)}")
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
    
    def analyze_video_content(self, video_path: str) -> Dict:
        """Analyze video content without classification (due to API limits)"""
        print(f"\n📊 Analyzing video content: {os.path.basename(video_path)}")
        
        # Get video info using ffprobe
        cmd = [
            "ffprobe", "-v", "quiet", "-print_format", "json", "-show_format", "-show_streams", video_path
        ]
        
        try:
            result = subprocess.run(cmd, capture_output=True, text=True, timeout=10)
            if result.returncode == 0:
                video_info = json.loads(result.stdout)
                
                # Extract key information
                format_info = video_info.get('format', {})
                streams = video_info.get('streams', [])
                
                video_stream = None
                for stream in streams:
                    if stream.get('codec_type') == 'video':
                        video_stream = stream
                        break
                
                analysis = {
                    "file_path": video_path,
                    "file_name": os.path.basename(video_path),
                    "duration": float(format_info.get('duration', 0)),
                    "size_bytes": int(format_info.get('size', 0)),
                    "bitrate": int(format_info.get('bit_rate', 0)),
                    "width": video_stream.get('width', 0) if video_stream else 0,
                    "height": video_stream.get('height', 0) if video_stream else 0,
                    "fps": eval(video_stream.get('r_frame_rate', '0/1')) if video_stream else 0,
                    "codec": video_stream.get('codec_name', 'unknown') if video_stream else 'unknown'
                }
                
                print(f"   📐 Resolution: {analysis['width']}x{analysis['height']}")
                print(f"   ⏱️ Duration: {analysis['duration']:.1f}s")
                print(f"   🎬 FPS: {analysis['fps']:.1f}")
                print(f"   💾 Size: {analysis['size_bytes']/1024/1024:.1f}MB")
                
                return analysis
            else:
                print(f"   ❌ FFprobe error: {result.stderr}")
                return {"error": "Failed to analyze video"}
                
        except Exception as e:
            print(f"   ❌ Error analyzing video: {e}")
            return {"error": str(e)}
    
    def create_frame_preview(self, frame_paths: List[str], output_dir: str, max_frames: int = 20):
        """Create a preview of extracted frames"""
        print(f"\n🖼️ Creating frame preview (max {max_frames} frames)")
        
        preview_dir = os.path.join(output_dir, "preview")
        os.makedirs(preview_dir, exist_ok=True)
        
        # Select frames for preview
        preview_frames = frame_paths[:max_frames] if len(frame_paths) > max_frames else frame_paths
        
        for i, frame_path in enumerate(preview_frames):
            if os.path.exists(frame_path):
                # Copy frame to preview directory
                preview_name = f"preview_{i+1:03d}.jpg"
                preview_path = os.path.join(preview_dir, preview_name)
                
                try:
                    # Use ffmpeg to resize for preview
                    cmd = [
                        "ffmpeg", "-y", "-i", frame_path,
                        "-vf", "scale=320:240",  # Resize to thumbnail
                        preview_path
                    ]
                    subprocess.run(cmd, capture_output=True, timeout=5)
                except:
                    # Fallback: just copy the file
                    import shutil
                    shutil.copy2(frame_path, preview_path)
        
        print(f"   ✅ Preview created in {preview_dir}")
    
    def run_complete_analysis(self, video_path: str, time_spans: List[Tuple[float, float]] = None) -> Dict:
        """Run complete analysis on a local video"""
        if time_spans is None:
            time_spans = [
                (0, 3),      # First 3 seconds
                (3, 6),      # Next 3 seconds  
                (6, 9),      # Next 3 seconds
                (9, 12),     # Next 3 seconds
                (12, 15),    # Next 3 seconds
            ]
        
        print("🚀 Starting Local Video Analysis")
        print("=" * 60)
        print(f"Video: {os.path.basename(video_path)}")
        print(f"Time Spans: {time_spans}")
        print("=" * 60)
        
        # Create output directory
        timestamp = datetime.now().strftime("%Y%m%d_%H%M%S")
        video_name = os.path.splitext(os.path.basename(video_path))[0]
        output_dir = f"local_analysis_{video_name}_{timestamp}"
        
        # Step 1: Analyze video content
        video_analysis = self.analyze_video_content(video_path)
        
        if "error" in video_analysis:
            print(f"❌ Video analysis failed: {video_analysis['error']}")
            return video_analysis
        
        # Step 2: Extract frames
        frame_paths = self.extract_frames_from_video(video_path, output_dir, time_spans)
        
        if not frame_paths:
            print("❌ No frames extracted. Exiting.")
            return {"error": "No frames extracted"}
        
        # Step 3: Create frame preview
        self.create_frame_preview(frame_paths, output_dir)
        
        # Step 4: Create analysis report
        self.create_analysis_report(video_analysis, frame_paths, time_spans, output_dir)
        
        # Step 5: Save complete results
        results = {
            "video_analysis": video_analysis,
            "time_spans": time_spans,
            "frame_count": len(frame_paths),
            "frame_paths": frame_paths,
            "output_directory": output_dir,
            "timestamp": datetime.now().isoformat()
        }
        
        results_path = os.path.join(output_dir, "analysis_results.json")
        with open(results_path, 'w') as f:
            json.dump(results, f, indent=2)
        
        print(f"\n✅ Analysis complete!")
        print(f"📁 Output directory: {output_dir}")
        print(f"📊 Results: {results_path}")
        
        return results
    
    def create_analysis_report(self, video_analysis: Dict, frame_paths: List[str], 
                            time_spans: List[Tuple[float, float]], output_dir: str):
        """Create a comprehensive analysis report"""
        report_path = os.path.join(output_dir, "analysis_report.md")
        
        with open(report_path, 'w') as f:
            f.write("# Local Video Analysis Report\n\n")
            f.write(f"**Generated**: {datetime.now().strftime('%Y-%m-%d %H:%M:%S')}\n\n")
            
            f.write("## Video Information\n\n")
            f.write(f"- **File**: {video_analysis['file_name']}\n")
            f.write(f"- **Duration**: {video_analysis['duration']:.1f} seconds\n")
            f.write(f"- **Resolution**: {video_analysis['width']}x{video_analysis['height']}\n")
            f.write(f"- **FPS**: {video_analysis['fps']:.1f}\n")
            f.write(f"- **Size**: {video_analysis['size_bytes']/1024/1024:.1f} MB\n")
            f.write(f"- **Codec**: {video_analysis['codec']}\n\n")
            
            f.write("## Frame Extraction Summary\n\n")
            f.write(f"- **Total Frames**: {len(frame_paths)}\n")
            f.write(f"- **Time Spans**: {len(time_spans)}\n")
            f.write(f"- **Frames per Span**: ~{len(frame_paths)//len(time_spans)}\n\n")
            
            f.write("## Time Span Breakdown\n\n")
            for i, (start, end) in enumerate(time_spans, 1):
                span_frames = len(frame_paths) // len(time_spans)
                f.write(f"### Span {i}: {start}s - {end}s\n")
                f.write(f"- **Duration**: {end - start:.1f} seconds\n")
                f.write(f"- **Frames**: ~{span_frames}\n\n")
            
            f.write("## Next Steps\n\n")
            f.write("1. **API Key Required**: To run Tree of Thought classification, a new OpenAI API key is needed\n")
            f.write("2. **Frame Analysis**: Frames are ready for classification once API access is restored\n")
            f.write("3. **Classification**: Use the extracted frames with the Tree of Thought system\n")
            f.write("4. **Visualization**: Create overlays and analysis reports\n\n")
            
            f.write("## Files Generated\n\n")
            f.write("- `analysis_results.json`: Complete analysis data\n")
            f.write("- `preview/`: Thumbnail previews of extracted frames\n")
            f.write("- `span_*/`: Frames organized by time span\n")
            f.write("- `analysis_report.md`: This report\n")
        
        print(f"📋 Analysis report created: {report_path}")

def main():
    """Main function for local video analysis"""
    
    # Initialize analyzer
    analyzer = LocalVideoAnalyzer()
    
    # Find local videos
    video_files = analyzer.find_local_videos()
    
    if not video_files:
        print("❌ No video files found")
        return
    
    # Show available videos
    print(f"\n📹 Available videos:")
    for i, video in enumerate(video_files[:10], 1):  # Show first 10
        print(f"   {i}. {os.path.basename(video)}")
    
    # Analyze the first video (or you can specify a particular one)
    if video_files:
        selected_video = video_files[0]  # Use first video
        print(f"\n🎬 Analyzing: {os.path.basename(selected_video)}")
        
        # Define time spans for analysis
        time_spans = [
            (0, 3),      # First 3 seconds
            (3, 6),      # Next 3 seconds  
            (6, 9),      # Next 3 seconds
            (9, 12),     # Next 3 seconds
            (12, 15),    # Next 3 seconds
        ]
        
        # Run analysis
        results = analyzer.run_complete_analysis(selected_video, time_spans)
        
        if "error" not in results:
            print(f"\n🎉 Analysis completed successfully!")
            print(f"📁 Check the output directory for results")
        else:
            print(f"❌ Analysis failed: {results['error']}")

if __name__ == "__main__":
    main()






















