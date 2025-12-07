#!/usr/bin/env python3
"""
Comprehensive overlay generator with HRNet pose visualization and per-frame metrics.

Called by the Go OverlayService as:
  python3 generate_comprehensive_overlay_api.py \
      --video <video_path> \
      --session-id <session_id> \
      --output <output_path> \
      --metrics-url <hrnet_metrics_server_url> (optional, defaults to http://127.0.0.1:8100)

It:
  - Reads the original video frame by frame
  - Calls HRNet metrics server per frame to get pose overlay (overlay_image_base64)
  - Loads classification results to show technique per frame
  - Loads agent insights for summary panel
  - Renders per-frame technique and metric bars
"""

from __future__ import annotations

import argparse
import base64
import json
import re
import sys
from pathlib import Path
from typing import Any, Dict, List, Optional

import cv2
import logging
import numpy as np
import requests

# Set up logging
logger = logging.getLogger(__name__)

# Import technique-to-metric mapping for fallback
try:
    # Try to import from metrics-server (parent directory)
    sys.path.insert(0, str(Path(__file__).parent.parent / "metrics-server"))
    from OFFICIAL_TECHNIQUE_METRIC_MAPPING import OFFICIAL_TECHNIQUE_METRIC_MAPPING, get_technique_metrics
    MAPPING_AVAILABLE = True
except ImportError:
    try:
        # Try alternative path
        sys.path.insert(0, str(Path(__file__).parent.parent.parent / "metrics-server"))
        from OFFICIAL_TECHNIQUE_METRIC_MAPPING import OFFICIAL_TECHNIQUE_METRIC_MAPPING, get_technique_metrics
        MAPPING_AVAILABLE = True
    except ImportError:
        # Fallback if mapping not available
        OFFICIAL_TECHNIQUE_METRIC_MAPPING = {}
        def get_technique_metrics(technique_name: str) -> dict:
            return {}
        MAPPING_AVAILABLE = False


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(description="Generate comprehensive overlay video with HRNet pose")
    parser.add_argument("--video", required=True, help="Path to source video file")
    parser.add_argument("--session-id", required=True, help="Session ID used to locate insights JSON")
    parser.add_argument("--output", required=True, help="Output video path")
    parser.add_argument("--metrics-url", default="http://127.0.0.1:8100", help="HRNet metrics server URL")
    parser.add_argument("--video-filename", default="", help="Original video filename for technique extraction")
    return parser.parse_args()


def load_classification_results(session_id: str) -> Dict[str, Any]:
    """Load classification results JSON if present."""
    base_dir = Path("pipeline_test_output")
    candidate = base_dir / "classification_results.json"
    if not candidate.exists():
        return {}
    
    try:
        with candidate.open("r", encoding="utf-8") as f:
            return json.load(f)
    except Exception:
        return {}


def load_metrics_results() -> Dict[str, Any]:
    """Load aggregated metrics results JSON if present."""
    base_dir = Path("pipeline_test_output")
    candidate = base_dir / "metrics_results.json"
    if not candidate.exists():
        return {}
    
    try:
        with candidate.open("r", encoding="utf-8") as f:
            return json.load(f)
    except Exception:
        return {}


def load_insights(session_id: str) -> Dict[str, Any]:
    """Load agent insights JSON if present."""
    base_dir = Path("pipeline_test_output")
    # Try multiple naming patterns
    candidates = [
        base_dir / f"{session_id}_agent_insights.json",
        base_dir / f"local_{session_id}_agent_insights.json",
        base_dir / "agent_insights_with_causal_analysis.json",
    ]
    
    for candidate in candidates:
        if candidate.exists():
            try:
                with candidate.open("r", encoding="utf-8") as f:
                    return json.load(f)
            except Exception:
                continue
    
    # Fallback: find most recent agent insights file
    try:
        insight_files = list(base_dir.glob("*agent_insights.json"))
        if insight_files:
            # Sort by modification time, most recent first
            insight_files.sort(key=lambda p: p.stat().st_mtime, reverse=True)
            with insight_files[0].open("r", encoding="utf-8") as f:
                return json.load(f)
    except Exception:
        pass
    
    return {}


def encode_frame_to_base64(frame: np.ndarray) -> str:
    """Encode a frame (BGR) to base64 data URI."""
    success, buffer = cv2.imencode(".jpg", frame)
    if not success:
        raise RuntimeError("Could not encode frame as JPEG")
    b64_data = base64.b64encode(buffer).decode("utf-8")
    return f"data:image/jpeg;base64,{b64_data}"


# COCO keypoints for pose drawing
COCO_KEYPOINTS = [
    "nose", "left_eye", "right_eye", "left_ear", "right_ear",
    "left_shoulder", "right_shoulder", "left_elbow", "right_elbow",
    "left_wrist", "right_wrist", "left_hip", "right_hip",
    "left_knee", "right_knee", "left_ankle", "right_ankle"
]

COCO_SKELETON = [
    [0, 1], [0, 2], [1, 3], [2, 4],  # Head
    [5, 6],  # Shoulders
    [5, 7], [7, 9],  # Left arm
    [6, 8], [8, 10],  # Right arm
    [5, 11], [6, 12], [11, 12],  # Torso
    [11, 13], [13, 15],  # Left leg
    [12, 14], [14, 16],  # Right leg
]


def draw_pose_from_keypoints(frame: np.ndarray, keypoints: List[List[Optional[float]]], width: int, height: int) -> np.ndarray:
    """Draw pose skeleton from keypoints as fallback when HRNet overlay is missing."""
    overlay = frame.copy()
    
    # Filter valid keypoints (x, y, confidence format)
    valid_points = {}
    for idx, kp in enumerate(keypoints[:17]):  # COCO has 17 keypoints
        if len(kp) >= 2 and kp[0] is not None and kp[1] is not None:
            x, y = float(kp[0]), float(kp[1])
            conf = float(kp[2]) if len(kp) > 2 else 1.0
            if 0 <= x < width and 0 <= y < height and conf > 0.1:
                valid_points[idx] = (int(x), int(y), conf)
    
    # Draw skeleton connections
    for connection in COCO_SKELETON:
        idx1, idx2 = connection[0], connection[1]
        if idx1 in valid_points and idx2 in valid_points:
            pt1 = (valid_points[idx1][0], valid_points[idx1][1])
            pt2 = (valid_points[idx2][0], valid_points[idx2][1])
            cv2.line(overlay, pt1, pt2, (0, 255, 255), 3)  # Cyan skeleton
    
    # Draw keypoint joints
    for idx, (x, y, conf) in valid_points.items():
        cv2.circle(overlay, (x, y), 5, (0, 255, 0), -1)  # Green joints
    
    return overlay


def decode_overlay_image(overlay_b64: str) -> Optional[np.ndarray]:
    """Decode overlay_image_base64 to BGR image."""
    if not overlay_b64:
        return None
    
    # Handle data URI format
    if "," in overlay_b64 and overlay_b64.startswith("data:image"):
        _, b64_data = overlay_b64.split(",", 1)
    else:
        b64_data = overlay_b64
    
    try:
        binary = base64.b64decode(b64_data)
        np_arr = np.frombuffer(binary, np.uint8)
        image = cv2.imdecode(np_arr, cv2.IMREAD_COLOR)
        return image
    except Exception:
        return None


def call_hrnet_metrics_server(frame: np.ndarray, frame_number: int, technique: str, metrics_url: str, video_filename: str = "", retry_count: int = 2) -> Optional[Dict[str, Any]]:
    """Call HRNet metrics server for a single frame with retry logic."""
    for attempt in range(retry_count + 1):
        try:
            frame_b64 = encode_frame_to_base64(frame)
            
            payload = {
                "frames": [
                    {
                        "frame_number": frame_number,
                        "technique": technique if technique != "unknown" else "unknown",  # Pass technique or let server extract
                        "image_base64": frame_b64,
                        "video_filename": video_filename,  # Pass filename so server can extract technique
                    }
                ],
                "detect_execution_phase": False,  # Disable for single-frame calls (requires multiple frames)
                "fps": 30.0  # Default FPS, could be extracted from video if needed
            }
            
            response = requests.post(
                f"{metrics_url}/metrics/analyze",
                json=payload,
                timeout=10.0,
            )
            
            if response.status_code == 200:
                results = response.json()
                if results and len(results) > 0:
                    return results[0]
            else:
                error_detail = "Unknown error"
                try:
                    error_response = response.json()
                    error_detail = error_response.get("detail", str(error_response))
                except:
                    error_detail = response.text[:200] if response.text else "No error details"
                
                # Only log on last attempt
                if attempt == retry_count:
                    print(f"⚠️  HRNet server returned {response.status_code} for frame {frame_number} after {retry_count + 1} attempts: {error_detail[:100]}", file=sys.stderr)
                elif "shape" in error_detail.lower() or "broadcast" in error_detail.lower():
                    # Shape mismatch errors are often transient - wait briefly and retry
                    import time
                    time.sleep(0.1)
                    continue
                    
        except requests.exceptions.Timeout:
            if attempt == retry_count:
                print(f"⚠️  HRNet server timeout for frame {frame_number} after {retry_count + 1} attempts", file=sys.stderr)
        except Exception as e:
            if attempt == retry_count:
                print(f"⚠️  Failed to call HRNet server for frame {frame_number} after {retry_count + 1} attempts: {e}", file=sys.stderr)
            else:
                import time
                time.sleep(0.1)
                continue
    
    return None


def extract_technique_from_filename(filename: str) -> str:
    """Extract technique name from video filename."""
    if not filename:
        return "unknown"
    
    # Get just the filename without extension
    name = Path(filename).stem
    
    # Remove common prefixes/suffixes
    name = name.replace("BB_", "").replace("FX_", "").replace("_", " ").strip()
    
    # Normalize to lowercase and replace spaces with underscores
    name = name.lower().replace(" ", "_")
    
    # Remove trailing numbers and version info
    name = re.sub(r'_\d+$', '', name)  # Remove trailing _1, _2, etc.
    name = re.sub(r'_\d+\.\d+$', '', name)  # Remove trailing _1.5, etc.
    
    # Map common variations to standard names
    technique_mapping = {
        "front_aerial": "bb_front_aerial",
        "side_aerial": "bb_side_aerial",
        "back_aerial": "bb_back_aerial",
        "back_salto": "back_salto",
        "front_salto": "front_salto",
        "back_tuck": "back_tuck",
        "front_tuck": "front_tuck",
        "back_handspring": "bb_back_handspring",
        "flicflac": "bb_flicflac",
        "ring_jump": "ring_jump",
        "split_leap": "split_leap",
        "switch_leap": "switch_leap",
        "split_jump": "split_jump",
        "jump": "jump",
        "leap": "leap",
        "pirouette": "pirouette",
        "turn": "turn",
    }
    
    # Try exact match first
    if name in technique_mapping:
        return technique_mapping[name]
    
    # Try partial matches
    for key, value in technique_mapping.items():
        if key in name or name in key:
            return value
    
    # If no match, return normalized name
    return name


def get_technique_for_frame(frame_idx: int, classification_data: Dict[str, Any], video_filename: str = "") -> str:
    """Get technique name for a given frame index.
    
    Priority:
    1. Classification data (if available)
    2. Metrics results (check if technique is in metrics)
    3. Video filename extraction (fallback)
    """
    # Try frame_mappings format (from Go server) - frame names are like "frame_000001.png"
    frame_mappings = classification_data.get("frame_mappings", {})
    if frame_mappings:
        # Frame indices are 0-based, but frame names are 1-based (frame_000001.png = frame 0)
        frame_name = f"frame_{frame_idx + 1:06d}.png"
        if frame_name in frame_mappings:
            action = frame_mappings[frame_name].get("action", "")
            if action and action != "unknown" and action != "transition":
                return action
    
    # Try techniques_detected array format (legacy)
    techniques = classification_data.get("techniques_detected", [])
    for tech in techniques:
        start = tech.get("start_frame", 0)
        end = tech.get("end_frame", 0)
        # Frame indices are 0-based in code, but JSON might be 1-based
        if start <= frame_idx + 1 <= end:
            technique = tech.get("technique", "")
            if technique and technique != "unknown":
                return technique
    
    # Fallback: Extract from video filename
    if video_filename:
        extracted = extract_technique_from_filename(video_filename)
        if extracted and extracted != "unknown":
            return extracted
    
    return "unknown"


def get_aggregated_technique_metrics(technique: str, metrics_data: Dict[str, Any], video_filename: str = "") -> Dict[str, float]:
    """Get aggregated metrics for a specific technique.
    
    If technique is "unknown", tries to extract from video filename and aggregate all metrics.
    """
    # If technique is unknown, try to extract from filename
    if technique in ["transition", "unknown"] and video_filename:
        technique = extract_technique_from_filename(video_filename)
    
    if not metrics_data or not technique or technique in ["transition", "unknown"]:
        return {}
    
    # Handle array format (from Go server)
    if isinstance(metrics_data, list):
        # Aggregate metrics for this technique from all frames
        # Also aggregate if frame technique is "unknown" but we have a valid technique
        technique_metrics = {}
        metric_counts = {}
        
        for frame_data in metrics_data:
            if isinstance(frame_data, dict):
                frame_technique = frame_data.get("technique", "unknown")
                # Match exact technique or if frame technique is unknown but we have a valid technique
                if frame_technique == technique or (frame_technique == "unknown" and technique != "unknown"):
                    frame_metrics = frame_data.get("metrics", {})
                    if isinstance(frame_metrics, dict):
                        for metric_name, metric_value in frame_metrics.items():
                            try:
                                value = float(metric_value)
                                # Skip NaN or invalid values
                                if isinstance(value, float) and (np.isnan(value) or np.isinf(value)):
                                    continue
                                if metric_name not in technique_metrics:
                                    technique_metrics[metric_name] = 0.0
                                    metric_counts[metric_name] = 0
                                technique_metrics[metric_name] += value
                                metric_counts[metric_name] += 1
                            except (ValueError, TypeError):
                                continue
        
        # Calculate averages
        for metric_name in technique_metrics:
            if metric_counts[metric_name] > 0:
                technique_metrics[metric_name] /= metric_counts[metric_name]
        
        return technique_metrics
    
    # Handle object format with techniques array
    techniques = metrics_data.get("techniques", [])
    for tech in techniques:
        if tech.get("technique") == technique:
            return tech.get("metrics", {})
    return {}


def draw_metrics_panel(
    frame: np.ndarray, 
    per_frame_metrics: Dict[str, float], 
    relevant_metrics: List[str], 
    technique: str,
    technique_metrics: Dict[str, float]
) -> np.ndarray:
    """Draw a metrics panel on the left side with technique-specific metrics."""
    h, w = frame.shape[:2]
    
    # Panel dimensions
    panel_x = 15
    panel_y = 70
    panel_w = 380
    panel_h = min(600, h - panel_y - 20)
    
    # Semi-transparent background
    overlay = frame.copy()
    cv2.rectangle(overlay, (panel_x, panel_y), (panel_x + panel_w, panel_y + panel_h), (30, 30, 30), -1)
    cv2.addWeighted(overlay, 0.7, frame, 0.3, 0, frame)
    
    # Border
    cv2.rectangle(frame, (panel_x, panel_y), (panel_x + panel_w, panel_y + panel_h), (102, 126, 234), 2)
    
    # Title
    cv2.putText(frame, "TECHNIQUE METRICS", (panel_x + 15, panel_y + 30),
                cv2.FONT_HERSHEY_SIMPLEX, 0.7, (255, 255, 0), 2)
    
    # Technique name - always show, even if "unknown" or "transition"
    if technique in ["transition", "unknown"]:
        technique_display = "No Technique Detected"
        color = (128, 128, 128)
        bg_color = (30, 30, 30)
    else:
        technique_display = technique.replace("bb_", "").replace("_", " ").title()
        color = (0, 255, 255)  # Cyan for detected techniques
        bg_color = (0, 100, 100)  # Dark cyan background
    
    # Draw technique label with background for better visibility
    text_size = cv2.getTextSize(f"Technique: {technique_display}", cv2.FONT_HERSHEY_SIMPLEX, 0.7, 2)[0]
    text_x = panel_x + 15
    text_y = panel_y + 60
    text_w = text_size[0] + 20
    text_h = text_size[1] + 10
    
    # Background rectangle
    cv2.rectangle(frame, (text_x - 5, text_y - text_h - 5), 
                  (text_x + text_w, text_y + 5), bg_color, -1)
    cv2.rectangle(frame, (text_x - 5, text_y - text_h - 5), 
                  (text_x + text_w, text_y + 5), color, 2)
    
    # Technique text - larger and more prominent
    cv2.putText(frame, f"TECHNIQUE: {technique_display}", (text_x, text_y),
                cv2.FONT_HERSHEY_SIMPLEX, 0.7, color, 2)
    
    y_offset = panel_y + 90
    line_height = 28
    
    # Get technique-specific priority metrics from mapping
    # Priority 1: Use relevant_metrics from HRNet (technique-specific from mapping)
    # Priority 2: Get from OFFICIAL_TECHNIQUE_METRIC_MAPPING directly (fallback)
    # Priority 3: Use aggregated technique_metrics keys (last resort)
    priority_metrics = []
    
    if relevant_metrics:
        # Use technique-specific metrics from HRNet (these come from the mapping)
        priority_metrics = relevant_metrics[:12]  # Top 12 technique-specific metrics
    elif MAPPING_AVAILABLE and technique and technique != "unknown":
        # Fallback: Get from mapping directly
        # Use the imported function from OFFICIAL_TECHNIQUE_METRIC_MAPPING
        if 'OFFICIAL_TECHNIQUE_METRIC_MAPPING' in globals():
            technique_info = OFFICIAL_TECHNIQUE_METRIC_MAPPING.get(technique, {})
            if technique_info:
                mapping_metrics = technique_info.get("relevant_metrics", [])
                # Filter to only metrics that are available in per_frame_metrics or technique_metrics
                available_metrics = set(per_frame_metrics.keys() if per_frame_metrics else [])
                available_metrics.update(technique_metrics.keys() if technique_metrics else [])
                priority_metrics = [m for m in mapping_metrics[:12] if m in available_metrics]
    
    # Final fallback: Use aggregated technique_metrics if no mapping available
    if not priority_metrics and technique_metrics:
        # Get top metrics from aggregated data
        priority_metrics = list(technique_metrics.keys())[:10]
    
    # Show LIVE per-frame metrics first (these are technique-specific for current frame)
    # Then show aggregated technique metrics as fallback
    displayed_metrics = False
    
    # Section 1: LIVE Per-Frame Metrics (from HRNet for this specific frame)
    if per_frame_metrics:
        cv2.putText(frame, "--- LIVE METRICS (Current Frame) ---", (panel_x + 15, y_offset),
                   cv2.FONT_HERSHEY_SIMPLEX, 0.5, (0, 255, 0), 1)  # Green for live
        y_offset += line_height
        
        # Debug: Log what we're trying to display
        if not priority_metrics:
            # If no priority metrics, try to show any available metrics
            priority_metrics = list(per_frame_metrics.keys())[:12]
        
        # Show technique-specific priority metrics from per-frame data
        # If not in per_frame_metrics, try technique_metrics (aggregated) as fallback
        metrics_shown = 0
        for metric_name in priority_metrics:
            # Try per_frame_metrics first, then technique_metrics as fallback
            value = None
            if metric_name in per_frame_metrics:
                value = per_frame_metrics[metric_name]
            elif metric_name in technique_metrics:
                value = technique_metrics[metric_name]
            
            if value is not None:
                # Skip NaN or invalid values
                if isinstance(value, float) and (np.isnan(value) or np.isinf(value)):
                    continue
                
                # Format based on metric type
                if "angle" in metric_name or "bend" in metric_name or "tuck" in metric_name:
                    text = f"{metric_name.replace('_', ' ').title()}: {value:.1f}°"
                elif "time" in metric_name:
                    text = f"{metric_name.replace('_', ' ').title()}: {value:.3f}s"
                elif "height" in metric_name or "elevation" in metric_name:
                    # Convert normalized height to meters if needed
                    if value < 10.0:  # Likely normalized (0-2 range)
                        text = f"{metric_name.replace('_', ' ').title()}: {value * 1.6:.2f}m"
                    else:  # Already in meters or pixels
                        text = f"{metric_name.replace('_', ' ').title()}: {value:.2f}m"
                elif "rotation" in metric_name:
                    text = f"{metric_name.replace('_', ' ').title()}: {value:.2f}"
                else:
                    text = f"{metric_name.replace('_', ' ').title()}: {value:.2f}"
                
                cv2.putText(frame, text, (panel_x + 20, y_offset),
                           cv2.FONT_HERSHEY_SIMPLEX, 0.55, (0, 255, 0), 2)  # Green for live metrics
                y_offset += line_height
                displayed_metrics = True
                metrics_shown += 1
                if y_offset > panel_y + panel_h - 30:
                    break
        
        # If we have relevant_metrics list, show those too
        if relevant_metrics and not displayed_metrics:
            for metric_name in relevant_metrics:
                if metric_name in per_frame_metrics:
                    value = per_frame_metrics[metric_name]
                    if isinstance(value, float) and (np.isnan(value) or np.isinf(value)):
                        continue
                    
                    # Format based on metric type
                    if "angle" in metric_name or "bend" in metric_name or "tuck" in metric_name:
                        text = f"{metric_name.replace('_', ' ').title()}: {value:.1f}°"
                    elif "time" in metric_name:
                        text = f"{metric_name.replace('_', ' ').title()}: {value:.3f}s"
                    elif "height" in metric_name or "elevation" in metric_name:
                        if value < 10.0:
                            text = f"{metric_name.replace('_', ' ').title()}: {value * 1.6:.2f}m"
                        else:
                            text = f"{metric_name.replace('_', ' ').title()}: {value:.2f}m"
                    else:
                        text = f"{metric_name.replace('_', ' ').title()}: {value:.2f}"
                    
                    cv2.putText(frame, text, (panel_x + 20, y_offset),
                               cv2.FONT_HERSHEY_SIMPLEX, 0.55, (0, 255, 0), 2)
                    y_offset += line_height
                    displayed_metrics = True
                    if y_offset > panel_y + panel_h - 30:
                        break
    
    # Section 2: Aggregated Technique Metrics (fallback if no live metrics)
    if not displayed_metrics and technique_metrics:
        cv2.putText(frame, "--- Technique Metrics (Avg) ---", (panel_x + 15, y_offset),
                   cv2.FONT_HERSHEY_SIMPLEX, 0.5, (255, 200, 0), 1)  # Yellow for aggregated
        y_offset += line_height
        
        # Show priority metrics from aggregated data
        for metric_name in priority_metrics:
            if metric_name in technique_metrics:
                value = technique_metrics[metric_name]
                # Skip NaN or invalid values
                if isinstance(value, float) and (np.isnan(value) or np.isinf(value)):
                    continue
                
                # Format based on metric type
                if "angle" in metric_name or "bend" in metric_name or "tuck" in metric_name:
                    text = f"{metric_name.replace('_', ' ').title()}: {value:.1f}°"
                elif "time" in metric_name:
                    text = f"{metric_name.replace('_', ' ').title()}: {value:.3f}s"
                elif "height" in metric_name or "elevation" in metric_name:
                    # Convert normalized height to meters if needed
                    if value < 10.0:  # Likely normalized (0-2 range)
                        text = f"{metric_name.replace('_', ' ').title()}: {value * 1.6:.2f}m"
                    else:  # Already in meters or pixels
                        text = f"{metric_name.replace('_', ' ').title()}: {value:.2f}m"
                elif "rotation" in metric_name:
                    text = f"{metric_name.replace('_', ' ').title()}: {value:.2f}"
                else:
                    text = f"{metric_name.replace('_', ' ').title()}: {value:.2f}"
                
                cv2.putText(frame, text, (panel_x + 20, y_offset),
                           cv2.FONT_HERSHEY_SIMPLEX, 0.55, (0, 255, 255), 2)  # Cyan for aggregated
                y_offset += line_height
                displayed_metrics = True
                if y_offset > panel_y + panel_h - 30:
                    break
        
        # If no priority metrics shown, show any available essential metrics
        if not displayed_priority:
            # Show essential metrics even if not in priority list
            essential_metrics = ["flight_time", "height_from_beam", "height_off_ground", "split_angle", 
                                "number_of_rotations", "pike_angle", "knee_bend"]
            for metric_name in essential_metrics:
                if metric_name in technique_metrics:
                    value = technique_metrics[metric_name]
                    if isinstance(value, float) and (np.isnan(value) or np.isinf(value)):
                        continue
                    
                    # Format based on metric type
                    if "angle" in metric_name or "bend" in metric_name or "tuck" in metric_name:
                        text = f"{metric_name.replace('_', ' ').title()}: {value:.1f}°"
                    elif "time" in metric_name:
                        text = f"{metric_name.replace('_', ' ').title()}: {value:.3f}s"
                    elif "height" in metric_name or "elevation" in metric_name:
                        if value < 10.0:
                            text = f"{metric_name.replace('_', ' ').title()}: {value * 1.6:.2f}m"
                        else:
                            text = f"{metric_name.replace('_', ' ').title()}: {value:.2f}m"
                    elif "rotation" in metric_name:
                        text = f"{metric_name.replace('_', ' ').title()}: {value:.2f}"
                    else:
                        text = f"{metric_name.replace('_', ' ').title()}: {value:.2f}"
                    
                    cv2.putText(frame, text, (panel_x + 20, y_offset),
                               cv2.FONT_HERSHEY_SIMPLEX, 0.55, (0, 255, 255), 2)
                    y_offset += line_height
                    displayed_priority = True
                    if y_offset > panel_y + panel_h - 30:
                        break
        
        y_offset += 10
    
    # If no metrics displayed at all, show message
    if not displayed_metrics:
        cv2.putText(frame, "No metrics available", (panel_x + 15, y_offset),
                   cv2.FONT_HERSHEY_SIMPLEX, 0.5, (128, 128, 128), 1)
        y_offset += line_height + 10
    
    return frame


def draw_insights_panel(frame: np.ndarray, insights_json: Dict[str, Any], current_technique: str = "") -> np.ndarray:
    """Draw agent insights panel on the right side - always visible."""
    h, w = frame.shape[:2]
    
    # Get insights - try different formats
    insights = []
    if "improvement_insights" in insights_json:
        insights = insights_json["improvement_insights"]
    elif "insights" in insights_json:
        if isinstance(insights_json["insights"], list):
            # Check if it's a nested format: [{"techniques": [{"insights": [...]}]}]
            if insights_json["insights"] and isinstance(insights_json["insights"][0], dict):
                if "techniques" in insights_json["insights"][0]:
                    # Flatten nested structure
                    for item in insights_json["insights"]:
                        for tech in item.get("techniques", []):
                            tech_name = tech.get("name", "")
                            tech_insights = tech.get("insights", [])
                            for insight in tech_insights:
                                insight["technique"] = tech_name
                                insights.append(insight)
                else:
                    insights = insights_json["insights"]
            else:
                insights = insights_json["insights"]
        elif isinstance(insights_json["insights"], dict) and "insights" in insights_json["insights"]:
            insights = insights_json["insights"]["insights"]
    
    if not insights or not isinstance(insights, list):
        # Show placeholder if no insights
        panel_w = 450
        panel_x = w - panel_w - 15
        panel_y = 30
        panel_h = 80
        
        overlay = frame.copy()
        cv2.rectangle(overlay, (panel_x, panel_y), (panel_x + panel_w, panel_y + panel_h), (0, 0, 0), -1)
        cv2.addWeighted(overlay, 0.65, frame, 0.35, 0, frame)
        cv2.rectangle(frame, (panel_x, panel_y), (panel_x + panel_w, panel_y + panel_h), (255, 200, 0), 2)
        cv2.putText(frame, "🤖 AI AGENT INSIGHTS", (panel_x + 10, panel_y + 30),
                   cv2.FONT_HERSHEY_SIMPLEX, 0.65, (255, 255, 0), 2)
        cv2.putText(frame, "No insights available", (panel_x + 10, panel_y + 60),
                   cv2.FONT_HERSHEY_SIMPLEX, 0.5, (128, 128, 128), 1)
        return frame
    
    # Filter insights for current technique if specified
    if current_technique and current_technique not in ["transition", "unknown"]:
        filtered = [i for i in insights if i.get("technique") == current_technique]
        if filtered:
            insights = filtered
    
    # Panel dimensions - make it taller to show more insights
    panel_w = 450
    panel_x = w - panel_w - 15
    panel_y = 30
    max_items = min(6, len(insights))
    panel_h = 40 + max_items * 30
    
    # Semi-transparent background
    overlay = frame.copy()
    cv2.rectangle(overlay, (panel_x, panel_y), (panel_x + panel_w, panel_y + panel_h), (0, 0, 0), -1)
    cv2.addWeighted(overlay, 0.65, frame, 0.35, 0, frame)
    
    # Border
    cv2.rectangle(frame, (panel_x, panel_y), (panel_x + panel_w, panel_y + panel_h), (255, 200, 0), 2)
    
    # Title
    cv2.putText(frame, "🤖 AI AGENT INSIGHTS", (panel_x + 10, panel_y + 30),
                cv2.FONT_HERSHEY_SIMPLEX, 0.65, (255, 255, 0), 2)
    
    y_offset = panel_y + 55
    line_height = 28
    
    for item in insights[:max_items]:
        # Get insight text - try multiple fields
        focus_area = item.get("focus_area", item.get("parameter", item.get("aspect", "metric")))
        current_val = item.get("current_value", "N/A")
        target_val = item.get("target_value", item.get("FIG_target", "N/A"))
        gap = item.get("gap", "")
        priority = item.get("priority", "MEDIUM")
        
        # Get recommendation/drill text
        recommendation = item.get("recommendation", "")
        if not recommendation:
            # Try drills field (array of strings)
            drills = item.get("drills", [])
            if drills and isinstance(drills, list) and len(drills) > 0:
                recommendation = drills[0]
        
        # Priority color
        if priority == "HIGH":
            priority_color = (0, 0, 255)  # Red
        elif priority == "MEDIUM":
            priority_color = (0, 165, 255)  # Orange
        else:
            priority_color = (0, 255, 255)  # Yellow
        
        # Main line: Metric name and values
        main_text = f"{focus_area.replace('_', ' ').title()}: {current_val} → {target_val}"
        if gap:
            main_text += f" (gap: {gap})"
        
        # Wrap text if too long
        max_chars = 55
        if len(main_text) > max_chars:
            # Split into multiple lines
            words = main_text.split()
            lines = []
            current_line = ""
            for word in words:
                if len(current_line + " " + word) <= max_chars:
                    current_line += (" " if current_line else "") + word
                else:
                    if current_line:
                        lines.append(current_line)
                    current_line = word
            if current_line:
                lines.append(current_line)
            
            for line in lines[:2]:  # Max 2 lines
                cv2.putText(frame, line, (panel_x + 15, y_offset),
                           cv2.FONT_HERSHEY_SIMPLEX, 0.5, (255, 255, 255), 1)
                y_offset += line_height - 5
        else:
            cv2.putText(frame, main_text, (panel_x + 15, y_offset),
                       cv2.FONT_HERSHEY_SIMPLEX, 0.5, (255, 255, 255), 1)
            y_offset += line_height - 5
        
        # Recommendation/drill line
        if recommendation:
            # Wrap recommendation text
            rec_text = f"→ {recommendation}"
            if len(rec_text) > max_chars:
                words = rec_text.split()
                rec_lines = []
                current_line = ""
                for word in words:
                    if len(current_line + " " + word) <= max_chars:
                        current_line += (" " if current_line else "") + word
                    else:
                        if current_line:
                            rec_lines.append(current_line)
                        current_line = word
                if current_line:
                    rec_lines.append(current_line)
                
                for line in rec_lines[:2]:  # Max 2 lines
                    cv2.putText(frame, line, (panel_x + 15, y_offset),
                               cv2.FONT_HERSHEY_SIMPLEX, 0.45, (200, 200, 200), 1)
                    y_offset += line_height - 5
            else:
                cv2.putText(frame, rec_text, (panel_x + 15, y_offset),
                           cv2.FONT_HERSHEY_SIMPLEX, 0.45, (200, 200, 200), 1)
                y_offset += line_height - 5
        
        if y_offset > panel_y + panel_h - 20:
            break
    
    return frame


def draw_frame_info(frame: np.ndarray, frame_idx: int, total_frames: int, fps: float, technique: str = "") -> np.ndarray:
    """Draw frame number, timestamp, and prominent technique label."""
    h, w = frame.shape[:2]
    frame_num = frame_idx + 1
    timestamp = frame_num / fps if fps > 0 else 0.0
    
    # Top-left: Frame info
    text = f"Frame: {frame_num}/{total_frames} | Time: {timestamp:.2f}s"
    (text_w, text_h), _ = cv2.getTextSize(text, cv2.FONT_HERSHEY_DUPLEX, 0.7, 2)
    
    # Background box for frame info
    cv2.rectangle(frame, (10, 5), (text_w + 30, text_h + 20), (0, 0, 0), -1)
    cv2.rectangle(frame, (10, 5), (text_w + 30, text_h + 20), (0, 255, 255), 2)
    
    cv2.putText(frame, text, (20, text_h + 10),
               cv2.FONT_HERSHEY_DUPLEX, 0.7, (0, 255, 255), 2)
    
    # Top-center: Large technique label (prominent)
    if technique and technique not in ["transition", "unknown"]:
        technique_display = technique.replace("bb_", "").replace("_", " ").upper()
        text_size = cv2.getTextSize(technique_display, cv2.FONT_HERSHEY_SIMPLEX, 1.2, 4)[0]
        text_x = (w - text_size[0]) // 2
        text_y = 60
        
        # Background for technique label (black with cyan border)
        padding = 20
        cv2.rectangle(frame, 
                     (text_x - padding, text_y - text_size[1] - padding),
                     (text_x + text_size[0] + padding, text_y + padding),
                     (0, 0, 0), -1)
        cv2.rectangle(frame,
                     (text_x - padding, text_y - text_size[1] - padding),
                     (text_x + text_size[0] + padding, text_y + padding),
                     (0, 255, 255), 4)
        
        # Technique text (large, bold, cyan)
        cv2.putText(frame, technique_display, (text_x, text_y),
                   cv2.FONT_HERSHEY_SIMPLEX, 1.2, (0, 255, 255), 4)
    
    return frame


def generate_overlay(video_path: Path, session_id: str, output_path: Path, metrics_url: str, video_filename: str = "") -> bool:
    """Generate comprehensive overlay video with HRNet pose and per-frame metrics."""
    cap = cv2.VideoCapture(str(video_path))
    if not cap.isOpened():
        print(f"❌ Could not open video: {video_path}", file=sys.stderr)
        return False
    
    fps = cap.get(cv2.CAP_PROP_FPS) or 30.0
    width = int(cap.get(cv2.CAP_PROP_FRAME_WIDTH))
    height = int(cap.get(cv2.CAP_PROP_FRAME_HEIGHT))
    total_frames = int(cap.get(cv2.CAP_PROP_FRAME_COUNT))
    
    print(f"📹 Video: {width}x{height} @ {fps:.1f} fps, {total_frames} frames")
    
    # Extract technique from video filename if provided
    detected_technique = extract_technique_from_filename(video_filename) if video_filename else "unknown"
    if detected_technique and detected_technique != "unknown":
        print(f"🏷️  Detected technique from filename: {detected_technique}")
    
    # Load classification, insights, and metrics data
    classification_data = load_classification_results(session_id)
    insights_json = load_insights(session_id)
    metrics_data = load_metrics_results()
    
    # Prepare output
    fourcc = cv2.VideoWriter_fourcc(*"mp4v")
    output_path.parent.mkdir(parents=True, exist_ok=True)
    out = cv2.VideoWriter(str(output_path), fourcc, fps, (width, height))
    
    if not out.isOpened():
        print(f"❌ Could not create output video: {output_path}", file=sys.stderr)
        cap.release()
        return False
    
    frame_idx = 0
    print(f"🎬 Processing {total_frames} frames with HRNet pose overlay...")
    
    # Store previous successful pose for fallback
    last_successful_pose_keypoints = None
    last_successful_overlay = None
    
    while True:
        ret, frame = cap.read()
        if not ret:
            break
        
        # Extract technique from video filename if provided (for fallback)
        if not video_filename:
            video_filename = video_path.name
        
        # Get technique for this frame (with filename fallback)
        technique = get_technique_for_frame(frame_idx, classification_data, video_filename)
        
        # If still unknown, use detected technique from filename
        if technique == "unknown" and detected_technique != "unknown":
            technique = detected_technique
        
        # If technique is "bb_jump", try to infer it might be "bb_ring_jump" for ring jump video
        if technique == "bb_jump" and "ring" in video_filename.lower():
            technique = "bb_ring_jump"
        
        # Get technique-specific aggregated metrics (with filename fallback)
        technique_metrics = get_aggregated_technique_metrics(technique, metrics_data, video_filename)
        
        # Call HRNet metrics server for this frame with correct technique and filename
        hrnet_result = call_hrnet_metrics_server(frame, frame_idx, technique, metrics_url, video_filename)
        
        # If HRNet returned metrics, merge them with technique_metrics
        if hrnet_result and hrnet_result.get("metrics"):
            hrnet_metrics = hrnet_result.get("metrics", {})
            # Merge: HRNet metrics override aggregated if available
            for key, value in hrnet_metrics.items():
                if isinstance(value, (int, float)) and not (np.isnan(value) if isinstance(value, float) else False):
                    technique_metrics[key] = value
            
            # Update technique from HRNet result if it's more specific
            hrnet_technique = hrnet_result.get("technique", "")
            if hrnet_technique and hrnet_technique != "unknown" and technique == "unknown":
                technique = hrnet_technique
        
        # Overlay pose skeleton if available
        pose_drawn = False
        if hrnet_result and hrnet_result.get("overlay_image_base64"):
            overlay_image = decode_overlay_image(hrnet_result["overlay_image_base64"])
            if overlay_image is not None:
                # Resize overlay to match frame if needed
                if overlay_image.shape[:2] != (height, width):
                    overlay_image = cv2.resize(overlay_image, (width, height))
                frame = overlay_image.copy()
                pose_drawn = True
                last_successful_overlay = overlay_image.copy()
                # Also store keypoints for fallback
                if hrnet_result.get("instances"):
                    instances = hrnet_result.get("instances", [])
                    primary_idx = hrnet_result.get("primary_instance_index", 0)
                    if primary_idx < len(instances):
                        last_successful_pose_keypoints = instances[primary_idx].get("keypoints", [])
        
        # Fallback 1: Draw pose from keypoints if overlay_image_base64 is missing
        if not pose_drawn and hrnet_result and hrnet_result.get("instances"):
            try:
                instances = hrnet_result.get("instances", [])
                if instances:
                    primary_idx = hrnet_result.get("primary_instance_index", 0)
                    if primary_idx < len(instances):
                        primary_instance = instances[primary_idx]
                        keypoints = primary_instance.get("keypoints", [])
                        if keypoints:
                            # Draw pose skeleton from keypoints
                            frame = draw_pose_from_keypoints(frame, keypoints, width, height)
                            pose_drawn = True
                            last_successful_pose_keypoints = keypoints
            except Exception as e:
                if frame_idx % 30 == 0:  # Log every 30 frames to avoid spam
                    print(f"⚠️  Could not draw fallback pose for frame {frame_idx}: {e}", file=sys.stderr)
        
        # Fallback 2: Use previous successful pose if current frame failed
        if not pose_drawn and last_successful_pose_keypoints:
            try:
                frame = draw_pose_from_keypoints(frame, last_successful_pose_keypoints, width, height)
                pose_drawn = True
                if frame_idx % 30 == 0:  # Log every 30 frames
                    print(f"⚠️  Using previous frame pose for frame {frame_idx} (HRNet failed)", file=sys.stderr)
            except Exception as e:
                if frame_idx % 30 == 0:
                    print(f"⚠️  Could not use previous pose for frame {frame_idx}: {e}", file=sys.stderr)
        
        # Fallback 3: Use previous successful overlay image (last resort)
        if not pose_drawn and last_successful_overlay is not None:
            # Blend previous overlay with current frame (transparent overlay)
            overlay_resized = cv2.resize(last_successful_overlay, (width, height))
            # Use alpha blending
            frame = cv2.addWeighted(frame, 0.7, overlay_resized, 0.3, 0)
            pose_drawn = True
            if frame_idx % 30 == 0:
                print(f"⚠️  Using previous frame overlay for frame {frame_idx} (HRNet failed)", file=sys.stderr)
        
        # Check if frame is in execution phase (technique start/end detected using joint acceleration)
        # Only show metrics panel during execution phase
        frame_in_execution_phase = False
        execution_phase = hrnet_result.get("execution_phase", {}) if hrnet_result else {}
        
        if execution_phase:
            # Check if frame is in execution phase
            frame_in_execution_phase = execution_phase.get("in_execution_phase", False)
            execution_start_frame = execution_phase.get("execution_start_frame")
            execution_end_frame = execution_phase.get("execution_end_frame")
            
            # Also check if frame_idx is within execution span (fallback check)
            if not frame_in_execution_phase and execution_start_frame is not None and execution_end_frame is not None:
                if execution_start_frame <= frame_idx <= execution_end_frame:
                    frame_in_execution_phase = True
        
        # Draw metrics panel with technique-specific metrics ONLY during execution phase
        # Use LIVE per-frame metrics from HRNet (these are technique-specific for the current frame)
        if frame_in_execution_phase:
            per_frame_metrics = hrnet_result.get("metrics", {}) if hrnet_result else {}
            relevant_metrics = hrnet_result.get("relevant_metrics", []) if hrnet_result else []
            
            # Debug logging
            if frame_idx % 30 == 0:  # Log every 30 frames
                print(f"Frame {frame_idx}: execution_phase={frame_in_execution_phase}, metrics_count={len(per_frame_metrics)}, relevant_metrics_count={len(relevant_metrics)}")
                if per_frame_metrics:
                    print(f"  Sample metrics: {list(per_frame_metrics.keys())[:10]}")
            
            # Log technique-specific metrics being used (for debugging)
            if relevant_metrics and technique != "unknown":
                print(f"Frame {frame_idx}: Technique '{technique}' has {len(relevant_metrics)} relevant metrics from mapping")
            
            # Merge per-frame metrics with aggregated technique metrics
            # Per-frame metrics take priority (they're live/current), aggregated are fallback
            live_technique_metrics = per_frame_metrics.copy() if per_frame_metrics else {}
            # Add any missing metrics from aggregated technique_metrics
            for key, value in technique_metrics.items():
                if key not in live_technique_metrics:
                    live_technique_metrics[key] = value
            
            frame = draw_metrics_panel(frame, per_frame_metrics, relevant_metrics, technique, live_technique_metrics)
        else:
            # Frame is outside execution phase - don't show metrics panel
            if frame_idx % 30 == 0:  # Debug logging
                print(f"Frame {frame_idx}: Outside execution phase (execution_phase={execution_phase})")
            pass
        
        # Draw insights panel (always visible, filtered by technique)
        frame = draw_insights_panel(frame, insights_json, technique)
        
        # Draw frame info with prominent technique label
        frame = draw_frame_info(frame, frame_idx, total_frames, fps, technique)
        
        # Write frame
        out.write(frame)
        frame_idx += 1
        
        # Progress
        if frame_idx % 30 == 0:
            progress = (frame_idx / total_frames) * 100
            print(f"   Progress: {progress:.1f}% ({frame_idx}/{total_frames} frames)", end="\r")
    
    print()  # New line after progress
    
    cap.release()
    out.release()
    
    print(f"✅ Overlay video created with {frame_idx} frames: {output_path}")
    return True


def main() -> None:
    args = parse_args()
    video_path = Path(args.video)
    output_path = Path(args.output)
    
    if not video_path.exists():
        print(f"❌ Video file not found: {video_path}", file=sys.stderr)
        sys.exit(1)
    
    video_filename = args.video_filename or video_path.name  # Use provided filename or extract from path
    success = generate_overlay(video_path, args.session_id, output_path, args.metrics_url, video_filename)
    if not success:
        sys.exit(1)


if __name__ == "__main__":
    main()
