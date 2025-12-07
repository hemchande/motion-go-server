# Tree of Thought: Hierarchical Gymnastics Action Classification

## Overview

The gymnastics action classification system now implements a **Tree of Thought (ToT)** approach, which uses hierarchical decision-making to classify gymnastics actions from video frames. This methodology starts with broad categories and progressively narrows down to specific actions across all gymnastics events.

## Why Tree of Thought?

### Benefits

1. **Improved Accuracy**: By breaking down complex classification into manageable steps, the AI makes fewer errors
2. **Better Explainability**: Each classification can be traced through the decision tree
3. **Consistent Logic**: All events follow the same hierarchical structure
4. **Reduced Ambiguity**: Clear decision points at each level eliminate confusion
5. **Scalable**: Easy to add new actions by extending the taxonomy tree

### Traditional vs Tree of Thought

**Traditional Approach** (Flat Classification):
```
Frame → Direct Classification → Action Class
```
Problem: AI must choose from 100+ classes simultaneously, leading to confusion between similar actions.

**Tree of Thought Approach** (Hierarchical):
```
Frame → Level 1 (Event) → Level 2 (Category) → Level 3 (Movement) → Level 4 (Details) → Action Class
```
Benefit: AI makes 4 simple decisions instead of 1 complex decision.

## The 4-Level Hierarchy

### Level 1: Event Type (Apparatus)
**Purpose**: Identify which gymnastics apparatus/event

**Categories**:
- `VT` - Vault
- `FX` - Floor Exercise  
- `BB` - Balance Beam
- `UB` - Uneven Bars
- `TR` - Transition (non-skill movement)

**Decision Criteria**:
- Visual environment (mat, beam, bars, runway)
- Context of movement

---

### Level 2: Element Category (Movement Family)
**Purpose**: Classify the broad type of movement

**Categories by Event**:

**Vault (VT)**:
- `vault_entry` - Entry movements (roundoff, run)
- `vault_flight` - Flight/salto phase

**Floor Exercise (FX) & Balance Beam (BB)**:
- `dance` - Leaps, jumps, hops (artistic elements)
- `turn` - Pivots and spins
- `tumbling` - Acrobatic flips and rotations
- `dismount` - Exit skills (BB only)

**Uneven Bars (UB)**:
- `circle` - Giant circles, clear circles, stalders
- `release` - Flight elements
- `transition_ub` - Bar-to-bar transitions
- `dismount` - Exit skills

**Decision Criteria**:
- Body position (upright vs inverted)
- Movement intent (artistic vs acrobatic)
- Phase of routine

---

### Level 3: Movement Type (Specific Pattern)
**Purpose**: Identify the specific movement pattern within the category

**Dance Category**:
- `leap` - One-foot takeoff, opposite-foot landing
- `jump` - Two-foot takeoff and landing
- `hop` - One-foot takeoff and landing (same foot)

**Turn Category**:
- `turn_upright` - Body stays vertical
- `turn_inverted` - Inverted rotation

**Tumbling Category**:
- `salto` - **NO hand support**, full rotation
- `aerial` - **NO hand support**, continuous flow
- `handspring` - **WITH hand support**
- `flicflac` - Back handspring **WITH hand support**
- `roundoff` - Entry skill **WITH hand support** + quarter turn

**Circle Category (UB)**:
- `giant_circle` - Full 360° rotation around bar
- `clear_circle` - Hip/pike circle
- `stalder` - Straddle circle

**Release Category (UB)**:
- `flight_release` - Release and re-grasp

**Critical Decision Points**:
- **Hand Contact** (most important for tumbling!)
  - Hands touch apparatus while inverted → flicflac/handspring/roundoff
  - NO hands touch → salto/aerial
- **Takeoff Pattern** (for dance)
  - One foot → leap or hop
  - Two feet → jump

---

### Level 4: Technical Details (Specific Characteristics)
**Purpose**: Analyze fine-grained technical properties

**Properties Analyzed**:

1. **Rotation Properties**:
   - `rotation_direction`: forward, backward, sideward
   - `rotation_count`: 1.0 (single), 2.0 (double)

2. **Body Shape**:
   - `tucked`: Knees bent 90°+, compact ball shape
   - `piked`: Hips bent, legs straight (V-shape)
   - `stretched`: Fully extended, straight line
   - `straddled`: Legs apart sideways

3. **Twist Properties**:
   - `twist_count`: 0, 0.5, 1.0, 1.5, 2.0, 2.5
   - Look for: Arms crossing, torso rotation on longitudinal axis

4. **Support Properties**:
   - `hand_support`: true/false
   - `takeoff_type`: one_foot, two_feet
   - `landing_type`: one_foot, two_feet, stepout

5. **Dance-Specific**:
   - `leg_position`: split, switch, ring, straddle, etc.
   - `turn_amount`: 0.25, 0.5, 1.0, 2.0, 3.0 (in full turns)

---

## Classification Examples

### Example 1: Balance Beam Split Leap

**Decision Process**:
```
Level 1 (Event): BB (Balance Beam)
  ↓ See narrow beam apparatus
Level 2 (Category): dance
  ↓ Body stays upright, artistic movement
Level 3 (Movement): leap
  ↓ One-foot takeoff and landing
Level 4 (Details): 
  - leg_position: split
  - NO leg exchange
  - forward direction
  
→ RESULT: bb_split_leap_forward (Class 48)
```

### Example 2: Balance Beam Salto Backward Tucked

**Decision Process**:
```
Level 1 (Event): BB (Balance Beam)
  ↓ See narrow beam apparatus
Level 2 (Category): tumbling
  ↓ Body goes UPSIDE DOWN (inverted)
Level 3 (Movement): salto
  ↓ NO hand contact with beam during rotation!
Level 4 (Details):
  - rotation_direction: backward
  - body_shape: tucked (knees bent)
  - rotation_count: 1.0 (single)
  - hand_support: false
  
→ RESULT: bb_salto_backward_tucked (Class 70)
```

### Example 3: Balance Beam Flicflac

**Decision Process**:
```
Level 1 (Event): BB (Balance Beam)
  ↓ See narrow beam apparatus
Level 2 (Category): tumbling
  ↓ Body goes UPSIDE DOWN (inverted)
Level 3 (Movement): flicflac
  ↓ HANDS TOUCH beam during inversion! ← KEY DISTINCTION
Level 4 (Details):
  - rotation_direction: backward
  - landing_type: two_feet
  - hand_support: true
  
→ RESULT: bb_flicflac_to_land_on_both_feet (Class 66)
```

### Example 4: Floor Exercise Double Salto Backward Tucked

**Decision Process**:
```
Level 1 (Event): FX (Floor Exercise)
  ↓ See large mat area
Level 2 (Category): tumbling
  ↓ Body goes UPSIDE DOWN (inverted)
Level 3 (Movement): salto
  ↓ NO hand contact with floor!
Level 4 (Details):
  - rotation_direction: backward
  - body_shape: tucked
  - rotation_count: 2.0 (TWO complete 360° rotations)
  - hand_support: false
  
→ RESULT: fx_double_salto_backward_tucked (Class 38)
```

### Example 5: Uneven Bars Giant Circle Backward

**Decision Process**:
```
Level 1 (Event): UB (Uneven Bars)
  ↓ See horizontal bars
Level 2 (Category): circle
  ↓ Circling around bar
Level 3 (Movement): giant_circle
  ↓ Full 360° rotation around bar
Level 4 (Details):
  - rotation_direction: backward
  - turn_amount: 0 (no pirouette)
  
→ RESULT: ub_giant_circle_backward (Class 79)
```

---

## Critical Decision Points

### 1. Hand Contact (Most Important for Tumbling!)

**Rule**: This is THE primary differentiator for tumbling elements.

**HANDS TOUCH apparatus while inverted**:
- → Balance Beam: FLICFLAC (66/67) or ROUNDOFF (68)
- → Floor: Not typically classified (focus on beam)
- → NOT salto, NOT aerial!

**NO HANDS, purely aerial**:
- → Balance Beam: SALTO (70/60/57/72/73/69/71/63/61) or AERIAL (62/64)
- → Floor: SALTO (24-40) or AERIAL (26)
- → NOT flicflac, NOT handspring!

### 2. Leg Exchange (For Leaps)

**SPLIT LEAP** (Class 48):
- Frame 1: Right leg front
- Frame 2-5: Right leg STILL front
- **NO LEG EXCHANGE**

**SWITCH LEAP** (Class 47):
- Frame 1: Right leg front
- Frame 3: Legs switching (mid-air exchange)
- Frame 5: Left leg NOW front
- **LEGS EXCHANGED**

**How to Detect**: Compare leg positions across frames in the sequence.

### 3. Body Shape (For Tumbling)

**TUCKED**:
- Knees bent 90°+
- Body rolled into tight ball
- Compact, round shape
- Examples: Classes 70, 57, 69, 63, 61

**PIKED**:
- Hips bent at 90°
- Legs STRAIGHT (knees locked)
- V-shape or L-shape
- Example: Class 71

**STRETCHED**:
- Fully extended
- Straight line from head to toes
- No bending at hips or knees
- Examples: Classes 60, 59, 72, 73, 31

### 4. Rotation Direction

**FORWARD**:
- Face points down first
- Body rotates forward over head
- Examples: Salto forward, aerial walkover forward

**BACKWARD**:
- Back arches first
- Body rotates backward
- Examples: Salto backward, flicflac

**SIDEWARD**:
- Lateral rotation
- Cartwheel-like motion
- Examples: Aerial cartwheel, salto sideward

### 5. Rotation Count

**SINGLE (1.0)**:
- One complete 360° rotation
- Typical duration: 6-10 frames @ 10fps
- Examples: Most saltos

**DOUBLE (2.0)**:
- Two complete 360° rotations (720° total)
- Typical duration: 10-16 frames @ 10fps
- Examples: Double saltos (Classes 69, 71, 31)

---

## Temporal Analysis

### Skill Phases

Every gymnastics element spans MULTIPLE consecutive frames:

1. **Setup Phase** (1-3 frames): Preparation, approach
2. **Takeoff Phase** (1-2 frames): Launch, push-off mechanics
3. **Execution/Flight Phase** (2-8 frames): Main technique in air/rotation
4. **Landing Phase** (1-3 frames): Contact, stabilization

### Skill Duration Guidelines

| Skill Type | Typical Duration (frames @ 10fps) |
|------------|-----------------------------------|
| Leaps | 3-7 frames |
| Jumps | 3-6 frames |
| Turns | 5-12 frames (varies by turn amount) |
| Single Saltos | 6-10 frames |
| Double Saltos | 10-16 frames |
| Flicflacs | 8-14 frames |
| Giant Circles | 8-15 frames |

### Critical Temporal Rules

1. **ALL frames of ONE technique must have the SAME classification**
   - Don't change classification mid-skill
   
2. **NOT every frame contains a skill**
   - Many frames are TRANSITIONS (standing, walking, preparing)
   
3. **When in doubt → mark as TRANSITION**
   - If unsure whether skill is still executing, mark as transition
   
4. **A batch of 10 frames often contains MULTIPLE skills**
   - Don't assume 1 batch = 1 skill

---

## Implementation Details

### File Structure

```
gymnastics-go-server/internal/services/
├── classification.go              # Main classification service
├── classification_taxonomy.go     # Hierarchical taxonomy definitions
└── ...
```

### Key Components

**1. Taxonomy Definitions** (`classification_taxonomy.go`):
- `GetTaxonomyTree()` - Returns complete hierarchical classification structure
- `GetCategoryTree()` - Returns categories organized by event
- `GetMovementTypes()` - Returns movement types organized by category

**2. Classification Service** (`classification.go`):
- Uses OpenAI Vision API with tree of thought prompt
- Processes frames in batches
- Maintains hierarchical decision logic

### Data Structures

```go
// Level 1: Event Type
type EventType string
const (
    EventVault       EventType = "VT"
    EventFloor       EventType = "FX"
    EventBeam        EventType = "BB"
    EventUnevenBars  EventType = "UB"
    EventTransition  EventType = "TR"
)

// Level 2: Element Category
type ElementCategory string
const (
    CategoryDance       ElementCategory = "dance"
    CategoryTurn        ElementCategory = "turn"
    CategoryTumbling    ElementCategory = "tumbling"
    // ... more categories
)

// Level 3: Movement Type
type MovementType string
const (
    MovementLeap        MovementType = "leap"
    MovementJump        MovementType = "jump"
    MovementSalto       MovementType = "salto"
    // ... more movement types
)

// Level 4: Technical Details
type TechnicalDetail struct {
    RotationDirection string
    RotationCount     float64
    BodyShape         string
    TwistCount        float64
    HandSupport       bool
    TakeoffType       string
    LandingType       string
    LegPosition       string
    TurnAmount        float64
}

// Complete classification node
type ClassificationNode struct {
    Level       int
    Event       EventType
    Category    ElementCategory
    Movement    MovementType
    Details     TechnicalDetail
    FineGymID   int
    Description string
}
```

---

## API Usage

### Classify Video Frames

**Endpoint**: `POST /api/v1/classify/video`

**Request**:
```bash
curl -X POST http://localhost:8080/api/v1/classify/video \
  -F "video=@gymnastics_routine.mp4" \
  -F "fps=10" \
  -F "start_time=0" \
  -F "end_time=30"
```

**Response**:
```json
{
  "job_id": "job_1234567890",
  "status": "pending",
  "frame_count": 300,
  "message": "Video processed successfully. Frames extracted and classification job submitted."
}
```

### Check Classification Status

**Endpoint**: `GET /api/v1/classify/job/:job_id`

**Response**:
```json
{
  "job_id": "job_1234567890",
  "status": "completed",
  "result": {
    "frame_mappings": {
      "frame_001.png": {
        "frame_name": "frame_001.png",
        "action": "bb_split_leap_forward",
        "class_id": 48
      },
      "frame_002.png": {
        "frame_name": "frame_002.png",
        "action": "bb_split_leap_forward",
        "class_id": 48
      }
      // ... more frames
    },
    "total_frames": 300,
    "batch_count": 30,
    "avg_batch_ms": 2500
  },
  "processing_time_ms": 75000
}
```

---

## Testing

### Manual Testing

Test the tree of thought classification with sample videos:

```bash
# Test with balance beam routine
curl -X POST http://localhost:8080/api/v1/classify/video \
  -F "video=@test_videos/balance_beam_routine.mp4" \
  -F "fps=10"

# Check results
curl http://localhost:8080/api/v1/classify/job/{job_id}
```

### Expected Results

The classification should follow the hierarchical structure:
1. Correctly identify event type (BB, FX, UB, VT)
2. Correctly categorize movements (dance, turn, tumbling, etc.)
3. Distinguish hand contact for tumbling elements
4. Identify specific technical details

---

## Performance Considerations

### Batch Processing

- Default batch size: 10 frames
- Concurrent workers: 4
- Timeout: 120 seconds per batch

### Optimization Tips

1. **Frame Rate**: Use 10 fps for best balance of detail and processing speed
2. **Video Length**: Process shorter segments (30-60 seconds) for faster results
3. **Concurrent Jobs**: Limit concurrent classification jobs to avoid API rate limits

---

## Future Enhancements

### Planned Improvements

1. **Multi-Stage Reasoning**:
   - Implement explicit multi-stage prompting
   - Each level gets its own API call for maximum accuracy

2. **Confidence Scoring**:
   - Add confidence scores at each decision level
   - Flag uncertain classifications for review

3. **Visual Decision Trees**:
   - Generate visual representation of classification path
   - Help users understand AI reasoning

4. **Training Data Generation**:
   - Use tree structure to generate training examples
   - Improve model fine-tuning

5. **Real-time Classification**:
   - Optimize for live video streams
   - Progressive classification as frames arrive

---

## Troubleshooting

### Common Issues

**Issue**: Classification inconsistent across similar frames
- **Solution**: Check that batch size isn't too large. Reduce to 5-8 frames.

**Issue**: Confusion between saltos and flicflacs
- **Solution**: Verify hand contact detection is working. Review frames manually.

**Issue**: Transitions classified as skills
- **Solution**: Adjust skill duration guidelines. Standing/walking should always be transitions.

**Issue**: Skills split across multiple classifications
- **Solution**: Ensure temporal consistency rules are being followed. All frames of one skill should have same classification.

---

## References

### FineGym Dataset

The classification uses the FineGym taxonomy, which includes:
- 99 gymnastics action classes
- 4 gymnastics events (VT, FX, BB, UB)
- Covers dance elements, tumbling, and apparatus-specific skills

### FIG Code of Points

Classifications follow the International Gymnastics Federation (FIG) Code of Points structure for skill definitions and naming conventions.

---

## Contact & Support

For issues or questions about the tree of thought classification system:
- Check logs in `gymnastics-go-server/server.log`
- Review batch processing results in classification job details
- Verify OpenAI API key is configured correctly

---

**Last Updated**: 2025-10-17  
**Version**: 1.0.0  
**Maintainer**: Gymnastics Analytics Team


