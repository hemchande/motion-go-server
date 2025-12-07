# Supervised Technique Analysis Integration

## 🎯 **Concept Overview**

Instead of calculating all metrics for every frame, use Tree of Thought classification to:
1. **Classify each frame** to determine the technique being performed
2. **Select specific metrics** based on the technique classification
3. **Calculate only relevant metrics** for that technique
4. **Create technique-to-metric mapping** for efficient analysis
5. **Generate targeted overlays** showing only relevant metrics

## 📊 **Technique-to-Metric Mapping**

### **Aerial Elements (Classes 26, 62, 64)**
```json
{
  "technique": "aerial",
  "relevant_metrics": [
    "takeoff_angle",
    "landing_angle", 
    "body_rotation_angle",
    "leg_split_angle",
    "flight_time",
    "landing_stability"
  ],
  "irrelevant_metrics": [
    "hand_contact_points",
    "bar_grip_angle",
    "circle_radius"
  ]
}
```

### **Salto Elements (Classes 25, 30, 60, 70, etc.)**
```json
{
  "technique": "salto",
  "relevant_metrics": [
    "rotation_angle",
    "body_shape_angle",
    "twist_count",
    "flight_time",
    "landing_angle"
  ],
  "irrelevant_metrics": [
    "leg_split_angle",
    "hand_contact_points",
    "bar_grip_angle"
  ]
}
```

### **Dance Elements (Classes 6, 11, 48, etc.)**
```json
{
  "technique": "dance",
  "relevant_metrics": [
    "leg_split_angle",
    "turn_angle",
    "takeoff_angle",
    "landing_angle",
    "body_alignment"
  ],
  "irrelevant_metrics": [
    "rotation_angle",
    "flight_time",
    "hand_contact_points"
  ]
}
```

### **Bar Elements (Classes 79, 82, 87, etc.)**
```json
{
  "technique": "bar_circle",
  "relevant_metrics": [
    "circle_radius",
    "bar_grip_angle",
    "body_angle",
    "rotation_speed"
  ],
  "irrelevant_metrics": [
    "flight_time",
    "leg_split_angle",
    "landing_angle"
  ]
}
```

## 🔧 **Implementation Architecture**

### **New Endpoint: `/analyzeTechnique`**

```python
@app.route('/analyzeTechnique', methods=['POST'])
def analyze_technique_supervised():
    """
    Supervised technique analysis using Tree of Thought classification
    to determine which metrics to calculate for each technique
    """
    
    # 1. Extract poses from video (reuse existing logic)
    poses = extract_poses_from_video(video_path)
    
    # 2. Classify each frame using Tree of Thought
    classifications = classify_frames_with_tree_of_thought(poses)
    
    # 3. Map techniques to relevant metrics
    technique_metrics = get_technique_metric_mapping()
    
    # 4. Calculate only relevant metrics for each technique
    supervised_metrics = calculate_supervised_metrics(poses, classifications, technique_metrics)
    
    # 5. Generate targeted overlay video
    overlay_video = create_targeted_overlay(video_path, supervised_metrics, classifications)
    
    # 6. Return results with technique-specific metrics
    return jsonify({
        "technique_classifications": classifications,
        "supervised_metrics": supervised_metrics,
        "overlay_video_url": overlay_video,
        "analysis_summary": generate_analysis_summary(supervised_metrics)
    })
```

## 📋 **Detailed Implementation Plan**

### **Step 1: Technique-to-Metric Mapping System**
```python
TECHNIQUE_METRIC_MAPPING = {
    # Aerials
    26: {  # Aerial Walkover Forward
        "name": "aerial_walkover_forward",
        "relevant_metrics": [
            "takeoff_angle", "landing_angle", "body_rotation_angle", 
            "leg_split_angle", "flight_time", "landing_stability"
        ],
        "critical_frames": ["takeoff", "mid_flight", "landing"],
        "visual_indicators": ["forward_rotation", "no_hand_contact", "stretched_body"]
    },
    
    62: {  # Aerial Cartwheel
        "name": "aerial_cartwheel",
        "relevant_metrics": [
            "takeoff_angle", "landing_angle", "lateral_rotation_angle",
            "leg_split_angle", "flight_time", "landing_stability"
        ],
        "critical_frames": ["takeoff", "mid_flight", "landing"],
        "visual_indicators": ["sideward_rotation", "no_hand_contact", "stretched_body"]
    },
    
    # Saltos
    25: {  # Salto Forward Tucked
        "name": "salto_forward_tucked",
        "relevant_metrics": [
            "rotation_angle", "body_shape_angle", "takeoff_angle",
            "landing_angle", "flight_time", "tuck_angle"
        ],
        "critical_frames": ["takeoff", "mid_rotation", "landing"],
        "visual_indicators": ["forward_rotation", "no_hand_contact", "tucked_body"]
    },
    
    # Dance Elements
    48: {  # Split Leap Forward
        "name": "split_leap_forward", 
        "relevant_metrics": [
            "leg_split_angle", "takeoff_angle", "landing_angle",
            "body_alignment", "leap_height", "landing_stability"
        ],
        "critical_frames": ["takeoff", "peak", "landing"],
        "visual_indicators": ["one_foot_takeoff", "split_position", "upright_body"]
    },
    
    # Bar Elements
    79: {  # Giant Circle Backward
        "name": "giant_circle_backward",
        "relevant_metrics": [
            "circle_radius", "bar_grip_angle", "body_angle",
            "rotation_speed", "handstand_angle", "circle_completion"
        ],
        "critical_frames": ["start", "mid_circle", "handstand"],
        "visual_indicators": ["hand_contact", "circular_motion", "stretched_body"]
    }
}
```

### **Step 2: Supervised Metric Calculation**
```python
def calculate_supervised_metrics(poses, classifications, technique_mapping):
    """Calculate only relevant metrics based on technique classification"""
    
    supervised_metrics = {}
    
    for frame_idx, pose in enumerate(poses):
        classification = classifications[frame_idx]
        technique_id = classification.get('class_id')
        
        if technique_id in technique_mapping:
            technique_info = technique_mapping[technique_id]
            relevant_metrics = technique_info['relevant_metrics']
            
            # Calculate only relevant metrics for this technique
            frame_metrics = {}
            for metric in relevant_metrics:
                frame_metrics[metric] = calculate_metric(pose, metric)
            
            supervised_metrics[frame_idx] = {
                'technique': technique_info['name'],
                'classification': classification,
                'metrics': frame_metrics,
                'confidence': classification.get('confidence', 0)
            }
        else:
            # Default: calculate basic metrics for unknown techniques
            supervised_metrics[frame_idx] = {
                'technique': 'unknown',
                'classification': classification,
                'metrics': calculate_basic_metrics(pose),
                'confidence': 0
            }
    
    return supervised_metrics
```

### **Step 3: Targeted Overlay Generation**
```python
def create_targeted_overlay(video_path, supervised_metrics, classifications):
    """Create overlay video showing only relevant metrics for each technique"""
    
    cap = cv2.VideoCapture(video_path)
    fps = int(cap.get(cv2.CAP_PROP_FPS))
    width = int(cap.get(cv2.CAP_PROP_FRAME_WIDTH))
    height = int(cap.get(cv2.CAP_PROP_FRAME_HEIGHT))
    
    fourcc = cv2.VideoWriter_fourcc(*'mp4v')
    out = cv2.VideoWriter('supervised_overlay.mp4', fourcc, fps, (width, height))
    
    frame_idx = 0
    while True:
        ret, frame = cap.read()
        if not ret:
            break
        
        if frame_idx in supervised_metrics:
            technique_data = supervised_metrics[frame_idx]
            technique_name = technique_data['technique']
            metrics = technique_data['metrics']
            
            # Draw technique-specific overlay
            overlay_frame = draw_technique_overlay(frame, technique_name, metrics)
            out.write(overlay_frame)
        else:
            # No classification for this frame
            out.write(frame)
        
        frame_idx += 1
    
    cap.release()
    out.release()
    
    return 'supervised_overlay.mp4'
```

### **Step 4: Technique-Specific Overlay Drawing**
```python
def draw_technique_overlay(frame, technique_name, metrics):
    """Draw overlay specific to the technique being performed"""
    
    overlay_frame = frame.copy()
    
    # Draw technique name
    cv2.putText(overlay_frame, f"Technique: {technique_name}", 
                (10, 30), cv2.FONT_HERSHEY_SIMPLEX, 1, (0, 255, 0), 2)
    
    # Draw relevant metrics based on technique
    y_offset = 60
    for metric_name, metric_value in metrics.items():
        if metric_value is not None:
            text = f"{metric_name}: {metric_value:.2f}"
            cv2.putText(overlay_frame, text, (10, y_offset), 
                       cv2.FONT_HERSHEY_SIMPLEX, 0.7, (255, 255, 255), 2)
            y_offset += 30
    
    # Draw technique-specific visual indicators
    if technique_name == "aerial_walkover_forward":
        draw_aerial_indicators(overlay_frame, metrics)
    elif technique_name == "salto_forward_tucked":
        draw_salto_indicators(overlay_frame, metrics)
    elif technique_name == "split_leap_forward":
        draw_leap_indicators(overlay_frame, metrics)
    elif technique_name == "giant_circle_backward":
        draw_circle_indicators(overlay_frame, metrics)
    
    return overlay_frame
```

## 🎯 **Benefits of Supervised Approach**

### **Efficiency**
- **50-80% reduction** in metric calculations
- **Faster processing** by avoiding irrelevant metrics
- **Targeted analysis** focusing on technique-specific measurements

### **Accuracy**
- **Technique-specific metrics** more relevant to performance
- **Reduced noise** from irrelevant measurements
- **Better visualization** showing only important data

### **Scalability**
- **Easy to add new techniques** by updating mapping
- **Modular metric system** for different apparatus
- **Extensible framework** for future technique additions

## 📊 **Output Format**

### **Supervised Analysis Result**
```json
{
  "video_id": "video_123",
  "analysis_type": "supervised_technique",
  "technique_classifications": [
    {
      "frame": 0,
      "technique": "aerial_walkover_forward",
      "class_id": 64,
      "confidence": 0.95,
      "time_span": "0.0-0.5s"
    }
  ],
  "supervised_metrics": {
    "0": {
      "technique": "aerial_walkover_forward",
      "metrics": {
        "takeoff_angle": 45.2,
        "landing_angle": 42.1,
        "body_rotation_angle": 180.0,
        "leg_split_angle": 165.3,
        "flight_time": 0.48,
        "landing_stability": 0.92
      }
    }
  },
  "analysis_summary": {
    "total_techniques": 5,
    "technique_breakdown": {
      "aerial_walkover_forward": 12,
      "split_leap_forward": 8,
      "transition": 15
    },
    "average_confidence": 0.87,
    "processing_time": "2.3s"
  },
  "overlay_video_url": "/videos/supervised_overlay_123.mp4"
}
```

This supervised approach will be much more efficient and provide more meaningful analysis by focusing only on the metrics that matter for each specific technique! 🎯






















