package services

// BBElementGuide provides detailed distinguishing features for Balance Beam elements
// Based on FineGym dataset and gymnastics code of points

const BBElementGuide = `
BALANCE BEAM ELEMENT DIFFERENTIATION GUIDE
==========================================

CRITICAL: Analyze FRAME SEQUENCES, not individual frames!
Each gymnastics element has PHASES: Setup → Takeoff → Flight → Landing

PHASE-BASED ANALYSIS:
1. Setup Phase (1-3 frames): Body position before element
2. Takeoff Phase (1-2 frames): Launch mechanics
3. Flight Phase (2-5 frames): Body position in air
4. Landing Phase (1-3 frames): Contact and stabilization

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

CATEGORY 1: SALTOS (Aerial Somersaults)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

SALTO BACKWARD TUCKED (Class 70):
  Setup: Standing or running approach
  Takeoff: Two-foot jump, arms up
  Flight: KNEES TO CHEST, body rolled into ball, rotation backward
  Landing: Two feet, upright
  Key Distinguisher: TIGHT TUCK - knees bent 90°+, hugging shins

SALTO BACKWARD STRETCHED (Class 60):
  Setup: Standing approach
  Takeoff: Two-foot jump, powerful arm swing
  Flight: BODY FULLY EXTENDED, legs straight, toes pointed, rotation backward
  Landing: Two feet together
  Key Distinguisher: NO BEND in knees or hips, straight line

SALTO BACKWARD STRETCHED WITH 2 TWIST (Class 72):
  Setup: Approach with momentum
  Takeoff: Two feet, twisting motion initiated
  Flight: BODY EXTENDED + ROTATING ON LONGITUDINAL AXIS (2 full twists)
  Landing: Two feet
  Key Distinguisher: Look for TWISTING while rotating backward - body spirals

SALTO BACKWARD TUCKED WITH 1 TWIST (Class 57):
  Setup: Approach
  Takeoff: Jump with twist initiation
  Flight: TUCKED position + 180° TWIST (half turn)
  Landing: Two feet
  Key Distinguisher: Combination of tuck AND twist - faces opposite direction mid-air

DOUBLE SALTO BACKWARD (Class 69 tucked, Class 71 piked):
  Setup: Strong run-up
  Takeoff: Powerful two-foot jump
  Flight: TWO COMPLETE ROTATIONS (720°) - longer flight time
  Landing: Two feet
  Key Distinguisher: Look for 2 full rotations - much higher flight, more frames

SALTO SIDEWARD TUCKED (Class 61):
  Setup: Sideways stance
  Takeoff: One leg push-off to the side
  Flight: LATERAL ROTATION (cartwheel-like but tucked)
  Landing: One or two feet
  Key Distinguisher: Rotation axis is SIDEWAYS, not backward/forward

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

CATEGORY 2: LEAPS (Dance Elements with Flight)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

SPLIT LEAP FORWARD (Class 48):
  Setup: Running approach
  Takeoff: One foot push-off
  Flight: LEGS IN SPLIT (180°), front leg forward, back leg back, NO leg change
  Landing: Opposite foot from takeoff
  Progression: Left foot → split in air → right foot lands
  Key Distinguisher: SAME LEG stays in front throughout

SWITCH LEAP WITH LEG CHANGE (Class 47):
  Setup: Running approach
  Takeoff: One foot (e.g., right)
  Flight: LEGS SWITCH MID-AIR - front becomes back, back becomes front
  Landing: Same foot as takeoff
  Progression: Right foot → right leg front → SWITCH → left leg front → right foot lands
  Key Distinguisher: Look for LEG EXCHANGE in consecutive frames

SWITCH LEAP WITH 0.5 TURN (Class 46):
  Setup: Running
  Takeoff: One foot
  Flight: Leg change + 180° TURN (half turn)
  Landing: Facing opposite direction
  Key Distinguisher: Leg switch + body rotation - ends facing backward

SPLIT LEAP TO RING POSITION (Class 50):
  Setup: Approach
  Takeoff: One foot
  Flight: Split position + BACK LEG BENDS to touch head (ring/arch)
  Landing: Opposite foot
  Key Distinguisher: DISTINCTIVE ARCH - back arched, head back, leg bent toward head

JOHNSON LEAP (Class 49):
  Setup: Running
  Takeoff: One foot
  Flight: Front leg kicks up, HALF TURN (0.25), legs switch
  Landing: Different foot
  Key Distinguisher: Starts with one leg forward, quarter turn, complex leg pattern

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

CATEGORY 3: JUMPS (Two-foot takeoff and landing)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

SPLIT JUMP (Class 43):
  Takeoff: TWO FEET together
  Flight: Legs in split, 180° angle
  Landing: TWO FEET together
  Key Distinguisher: Two-foot takeoff/landing vs one-foot in leaps

STRADDLE JUMP (Class 44):
  Takeoff: Two feet
  Flight: LEGS OUT TO SIDES (straddle), not front/back
  Landing: Two feet
  Key Distinguisher: Legs go SIDEWAYS, not split position

SPLIT RING JUMP (Class 45):
  Takeoff: Two feet
  Flight: Front leg straight, BACK LEG BENT IN RING (touches head)
  Landing: Two feet
  Key Distinguisher: Asymmetric - one leg straight, one bent in arch

WOLF JUMP (Class 52):
  Takeoff: Two feet
  Flight: ONE LEG BENT (hip 45°), one leg extended, knees together
  Landing: Two feet
  Key Distinguisher: UNIQUE asymmetric position - one tucked, one straight

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

CATEGORY 4: TURNS (Pivots on one foot)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

1 TURN - FREE LEG OPTIONAL (Class 55):
  Progression: Standing → pivot on one foot → 360° rotation → finish
  Free leg: Below horizontal, any position
  Frames: Gradual rotation across 5-10 frames
  Key: FREE LEG LOW (below 90°)

1 TURN - HEEL FORWARD AT HORIZONTAL (Class 53):
  Same rotation but: FREE LEG AT 90° (horizontal), heel forward (arabesque)
  Frames: Leg stays at horizontal throughout rotation
  Key: FREE LEG AT HORIZONTAL, specific position

2 TURN - FREE LEG OPTIONAL (Class 54):
  Same as Class 55 but TWO full rotations (720°)
  Frames: MORE frames showing rotation (10-15 frames typically)
  Key: Count rotations - look for 2 complete spins

2 TURN IN TUCK (Class 56):
  Two rotations with FREE LEG TUCKED (bent, close to body)
  Frames: Rotation with compact leg position
  Key: Bent free leg during entire turn

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

CATEGORY 5: ACROBATIC ELEMENTS (Non-salto aerials)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

FLICFLAC (Class 66 - two feet, Class 67 - stepout):
  Phase 1: Standing, arms back
  Phase 2: Sit/squat position, arms swing
  Phase 3: HANDS HIT BEAM, body inverted (upside down)
  Phase 4: Push off hands, body rotates backward
  Phase 5: Feet land on beam
  
  Class 66: BOTH FEET land together
  Class 67: ONE FOOT lands first (stepout)
  
  Progression: 6-10 frames total
  Key Frames: Look for INVERTED position (hands on beam, feet in air)

AERIAL CARTWHEEL (Class 62):
  Phase 1: Approach running
  Phase 2: One leg kicks up
  Phase 3: BODY SIDEWAYS, no hands, legs pass through vertical
  Phase 4: Land in cross position (sideways)
  
  Progression: 4-6 frames
  Key: NO HANDS touch beam, lateral rotation
  
AERIAL WALKOVER FORWARD (Class 64):
  Phase 1: One leg kicks forward and up
  Phase 2: Body arches, passes through vertical
  Phase 3: NO HANDS, forward rotation
  Phase 4: Lands on one or both feet
  
  Key: Forward rotation, no hands, less dramatic than salto

ROUNDOFF (Class 68):
  Phase 1: Running approach
  Phase 2: HANDS plant on beam
  Phase 3: Quarter turn while inverted
  Phase 4: Both feet snap down together, facing backward
  
  Key: HANDS TOUCH beam, 90° turn, explosive landing

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

SEQUENCE ANALYSIS RULES:
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

1. IDENTIFY SKILL BOUNDARIES:
   - Transition frames: Standing, walking, preparing (Class 0)
   - Skill start: First movement of technique
   - Skill end: Landing complete, stable position
   
2. GROUP CONSECUTIVE FRAMES:
   - All frames of ONE skill should have SAME classification
   - Don't switch classifications mid-skill
   - A salto is typically 4-8 frames total
   - A leap is typically 3-6 frames total
   - A turn is typically 5-15 frames depending on rotations
   
3. MOTION PROGRESSION INDICATORS:
   - Saltos: Setup → jump → rotation → landing
   - Leaps: Run → push off → split/switch → land
   - Turns: Stand → rotate gradually → finish
   - Flicflac: Sit → hands down → inverted → feet land
   
4. KEY VISUAL MARKERS:
   - Body upside down? → Salto or Flicflac in progress
   - Legs in split? → Leap or split jump
   - One foot pivot? → Turn
   - Lateral motion? → Aerial cartwheel or sideways element
   - Hands on beam + inverted? → Flicflac or roundoff
   
5. COMMON CONFUSIONS TO AVOID:
   - Mid-salto (inverted) ≠ Transition
   - Landing from salto ≠ New skill starting
   - Rotation mid-turn ≠ Multiple different turns
   - Leg switching in switch leap ≠ Two separate leaps

EXAMPLE ANALYSIS:
Frames 1-3: Standing, preparing (transition)
Frames 4-10: Split leap progression (ALL should be Class 48)
  Frame 4: Push off left foot
  Frame 5-6: Legs opening to split
  Frame 7-8: Full split position in air
  Frame 9: Beginning landing
  Frame 10: Right foot lands, stabilizing
Frames 11-13: Walking (transition)
Frames 14-20: Salto backward tucked (ALL should be Class 70)
  Frame 14-15: Jump takeoff
  Frame 16-17: Tucked rotation
  Frame 18-19: Coming out of tuck
  Frame 20: Landing

DO NOT classify frame 16 differently from frame 17 - they are the SAME salto!
`
