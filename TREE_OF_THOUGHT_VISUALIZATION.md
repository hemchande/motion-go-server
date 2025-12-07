# Tree of Thought Classification Visualization

## 🌳 Complete Tree Structure

```
GYMNASTICS ACTION CLASSIFICATION
├── LEVEL 1: EVENT TYPE (Apparatus)
│   ├── VT (Vault)
│   ├── FX (Floor Exercise) 
│   ├── BB (Balance Beam)
│   ├── UB (Uneven Bars)
│   └── TR (Transition)
│
├── LEVEL 2: ELEMENT CATEGORY (Broad Movement Type)
│   ├── Dance (Leaps, jumps, hops)
│   ├── Turn (Pivots and spins)
│   ├── Tumbling (Acrobatic skills)
│   ├── Circle (Giant circles, clear circles)
│   ├── Release (Flight elements)
│   ├── Transition (Bar-to-bar transitions)
│   └── Dismount (Exit skills)
│
├── LEVEL 3: MOVEMENT TYPE (Specific Classification)
│   ├── Dance Types:
│   │   ├── Leap (one-foot takeoff/landing)
│   │   ├── Jump (two-foot takeoff/landing)
│   │   └── Hop (one-foot takeoff/landing)
│   │
│   ├── Turn Types:
│   │   ├── Turn Upright (standing turns)
│   │   └── Turn Inverted (inverted turns)
│   │
│   ├── Tumbling Types:
│   │   ├── Salto (no hand support)
│   │   ├── Aerial (no hand support, continuous)
│   │   ├── Handspring (hand support)
│   │   ├── Flicflac (back handspring)
│   │   └── Roundoff (entry skill)
│   │
│   ├── Circle Types:
│   │   ├── Giant Circle
│   │   ├── Clear Circle
│   │   └── Stalder
│   │
│   └── Release Types:
│       └── Flight Release
│
└── LEVEL 4: TECHNICAL DETAILS (Specific Characteristics)
    ├── Rotation Properties:
    │   ├── Direction (forward/backward/sideward)
    │   ├── Count (1.0, 1.5, 2.0, etc.)
    │   └── Twist Count (0, 0.5, 1.0, 1.5, 2.0, 2.5, etc.)
    │
    ├── Body Shape:
    │   ├── Tucked (knees bent)
    │   ├── Piked (hips bent)
    │   ├── Stretched (straight body)
    │   └── Straddled (legs apart)
    │
    ├── Support Properties:
    │   ├── Hand Support (true/false)
    │   ├── Takeoff Type (one_foot/two_feet)
    │   └── Landing Type (one_foot/two_feet/stepout)
    │
    ├── Dance-Specific:
    │   ├── Leg Position (split/switch/ring/straddle)
    │   └── Turn Amount (0.25, 0.5, 1.0, 2.0, 3.0)
    │
    └── Critical Distinctions:
        ├── Hand Contact Checkpoint
        ├── Rotation Direction Checkpoint
        └── Temporal Consistency Checkpoint
```

## 🎯 Decision Tree Examples

### Example 1: Front Aerial (Class 64)
```
Level 1: BB (Balance Beam) ← See narrow beam
Level 2: Tumbling ← Body goes UPSIDE DOWN (inverted)
Level 3: Aerial ← NO hand contact with beam!
Level 4: Forward rotation, stretched body, single rotation
→ RESULT: bb_free_aerial_walkover_forward (Class 64)
```

### Example 2: Aerial Cartwheel (Class 62)
```
Level 1: BB (Balance Beam) ← See narrow beam
Level 2: Tumbling ← Body goes UPSIDE DOWN (inverted)
Level 3: Aerial ← NO hand contact with beam!
Level 4: Sideward rotation, stretched body, single rotation
→ RESULT: bb_free_aerial_cartwheel_landing_in_cross_position (Class 62)
```

### Example 3: Flicflac (Class 66)
```
Level 1: BB (Balance Beam) ← See narrow beam
Level 2: Tumbling ← Body goes UPSIDE DOWN (inverted)
Level 3: Flicflac ← HANDS TOUCH beam during inversion!
Level 4: Backward rotation, lands on both feet
→ RESULT: bb_flicflac_to_land_on_both_feet (Class 66)
```

## 🔍 Critical Decision Points

### Hand Contact Checkpoint (Level 3)
```
Is the gymnast's body inverted (upside down)?
├── NO → Dance or Turn category
└── YES → Tumbling category
    ├── Do hands touch the apparatus?
    │   ├── YES → Handspring/Flicflac/Roundoff
    │   └── NO → Salto/Aerial
    └── What type of no-hand movement?
        ├── Single rotation → Salto
        └── Continuous rotation → Aerial
```

### Rotation Direction Checkpoint (Level 4)
```
For Aerials and Saltos:
├── Check leg split in mid-air (Frame N+2):
│   ├── Legs split FRONT-to-BACK? → FORWARD rotation
│   └── Legs split SIDE-to-SIDE? → SIDEWARD rotation
└── Check landing orientation:
    ├── Faces SAME direction as start? → FORWARD
    └── Faces PERPENDICULAR (90° turned)? → SIDEWARD
```

## 📊 Classification Flow

### Step-by-Step Process
1. **Frame Analysis**: Examine each frame in sequence
2. **Level 1 Decision**: Identify apparatus (VT/FX/BB/UB/TR)
3. **Level 2 Decision**: Categorize movement type
4. **Level 3 Decision**: Determine specific movement
5. **Level 4 Decision**: Analyze technical details
6. **Validation**: Self-check all levels
7. **Output**: Final classification with confidence

### Temporal Consistency Rules
- All frames of the same skill must have identical classification
- Transitions between skills are marked as "transition"
- Skill boundaries are clearly defined
- No mid-skill classification changes

## 🎯 Success Metrics

### Level-by-Level Accuracy Targets
- **Level 1 (Event)**: 99%+ accuracy
- **Level 2 (Category)**: 95%+ accuracy  
- **Level 3 (Movement)**: 90%+ accuracy
- **Level 4 (Details)**: 85%+ accuracy

### Critical Distinction Accuracy
- **Hand Contact**: 100% accuracy (aerial vs flicflac)
- **Rotation Direction**: 95%+ accuracy (forward vs sideward)
- **Body Shape**: 90%+ accuracy (tucked/piked/stretched)
- **Twist Count**: 85%+ accuracy

## 🔧 Prompt Structure

The Tree of Thought is implemented in the classification prompt with:

1. **Hierarchical Instructions**: Step-by-step decision process
2. **Critical Checkpoints**: Explicit decision points
3. **Visual Cue Guidance**: Frame-by-frame analysis
4. **Self-Validation**: Multi-level verification
5. **Examples**: Concrete classification examples
6. **Error Prevention**: Common mistake avoidance

This structure ensures that the AI model follows a logical, hierarchical approach to classification, reducing errors and improving accuracy at each level of detail.























