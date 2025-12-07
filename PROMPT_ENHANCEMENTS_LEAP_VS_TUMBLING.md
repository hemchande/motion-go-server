# Prompt Enhancements: Leap vs Tumbling Distinction

## 🎯 Enhancement Date: October 12, 2025

### Motivation
The AI was confusing:
1. **Switch leap (47) vs Split leap (48)** - Not detecting leg exchange
2. **Dance elements vs Tumbling** - Categorization issues
3. **Salto detection** - Batch failures and missed classifications

---

## 📚 What Was Added to the Prompt

### 1. FineGym Set Structure (NEW!)

Added explicit categorization of all Balance Beam elements by FineGym sets:

```
SET 31: LEAP, JUMP, HOP (Dance Elements) - Classes 41-52
  • Characterized by: Artistic movement, minimal rotation, no inversions
  • NO hands touch beam, NO full body inversions
  • Focus: Leg positions, splits, height, grace
  • Examples: Split leap (48), Switch leap (47), Jumps (43-45)

SET 32: TURNS (Pivots) - Classes 53-56
  • Characterized by: Rotation on one foot while upright (NOT inverted)
  • Body stays relatively vertical, spinning around axis
  • Classes 53-56: Various turn amounts and free leg positions

SET 33: FLIGHT SALTO (Tumbling - Aerial Flips) - Classes 57-64, 69-73
  • Characterized by: FULL BODY ROTATION in air, NO HAND SUPPORT
  • Gymnast goes UPSIDE DOWN during rotation
  • 360° or 720° rotations (single or double)
  • Examples: Salto backward tucked (70), Salto stretched (60)

SET 34: FLIGHT HANDSPRING (Tumbling - Hand Supported) - Classes 65-68
  • Characterized by: Body inversion WITH HAND SUPPORT on beam
  • HANDS MUST TOUCH BEAM while inverted
  • Examples: Flicflac (66/67), Roundoff (68)

SET 35: DISMOUNTS (Exit Skills) - Overlap with Set 33 (Classes 69-73)
  • Double saltos and advanced skills
  • Often used to dismount from beam
```

### 2. Critical Category Distinction (NEW!)

```
⚠️⚠️⚠️ CRITICAL CATEGORY DISTINCTION: ⚠️⚠️⚠️
DANCE ELEMENTS (Leaps/Jumps/Turns) vs TUMBLING (Saltos/Flicflacs):

DANCE ELEMENTS:
  • NO full body inversion (gymnast stays relatively upright)
  • Focus on leg positions, splits, artistic movement
  • Leaps: 3-7 frames typically
  • Rotation < 360° (quarter/half turns at most)

TUMBLING:
  • FULL body goes UPSIDE DOWN (inverted)
  • Complete rotations (360°, 720°)
  • Flicflacs: 8-14 frames with hands on beam
  • Saltos: 6-12 frames, purely aerial
```

### 3. Enhanced Split vs Switch Leap Detection (MASSIVELY EXPANDED!)

**Before:**
```
- SPLIT LEAP (Class 48): One leg stays front throughout
- SWITCH LEAP (Class 47): Legs CHANGE positions mid-air
  * Key: Look for leg exchange in consecutive frames
```

**After:**
```
⚠️ CRITICAL: SPLIT LEAP (48) vs SWITCH LEAP (47) - MOST COMMONLY CONFUSED!

SPLIT LEAP FORWARD (Class 48):
  Frame-by-frame progression:
  • Frame 1: Right leg FRONT, left leg back (starting position)
  • Frame 2-3: Push off left foot, right leg stays FRONT
  • Frame 4-5: Airborne, right leg STILL FRONT, left leg STILL BACK
  • Frame 6: Land on left foot (OPPOSITE foot from takeoff)
  ⚠️ KEY: Same leg stays in front throughout - NO LEG EXCHANGE!
  Landing foot: OPPOSITE from takeoff

SWITCH LEAP (bb_switch_leap_leap_forward_with_leg_change - Class 47):
  Frame-by-frame progression:
  • Frame 1: Right leg FRONT, left leg back (starting position)
  • Frame 2: Push off right foot, legs begin to switch
  • Frame 3-4: MID-AIR LEG EXCHANGE - right and left legs swap positions! ← CRITICAL MOMENT
  • Frame 5: Left leg now FRONT, right leg now BACK (SWITCHED!)
  • Frame 6: Land on right foot (SAME foot as takeoff)
  ⚠️ KEY: Legs EXCHANGE positions mid-air - front becomes back, back becomes front!
  ⚠️ LOOK FOR: Frame N shows right front, Frame N+2 shows left front = LEG SWITCH!
  Landing foot: SAME as takeoff (because legs switched)

HOW TO DISTINGUISH IN CONSECUTIVE FRAMES:
  SPLIT LEAP: Frame 3 right-front → Frame 4 right-front → Frame 5 right-front (NO CHANGE)
  SWITCH LEAP: Frame 3 right-front → Frame 4 SWITCHING → Frame 5 left-front (CHANGE!)
```

### 4. Enhanced Step 5 - Distinction Logic (EXPANDED!)

Added **LEG EXCHANGE DETECTION** section:

```
5. DISTINGUISH similar elements by:
   - HAND CONTACT (most critical!)
     * Hands touch beam while inverted → FLICFLAC or ROUNDOFF
     * NO hands, purely aerial → SALTO or AERIAL (cartwheel/walkover)
   
   - LEG EXCHANGE DETECTION (for leaps - very important!)  ← NEW!
     * SPLIT LEAP (48): Same leg front in frames 1,2,3,4,5 (NO exchange)
     * SWITCH LEAP (47): Right leg front in frame 1-2, LEFT leg front in frame 4-5 (EXCHANGE!)
     ⚠️ Watch the SEQUENCE: Which leg is forward changes = SWITCH, stays same = SPLIT
   
   - Body position (for tumbling):
     * Tucked: knees bent 90°+, ball shape
     * Stretched: completely straight, no bending
     * Piked: hips bent, legs straight
   
   - Rotation direction:
     * Backward with hands → FLICFLAC
     * Backward no hands → SALTO BACKWARD
     * Forward no hands → SALTO FORWARD or AERIAL WALKOVER
     * Sideways no hands → AERIAL CARTWHEEL
   
   - Dance vs Tumbling:  ← NEW!
     * Body stays upright, no full inversion → DANCE (leap/jump/turn)
     * Body goes fully upside down → TUMBLING (salto/flicflac)
   
   - Rotation count: 1 turn vs 2 turns (count frames of rotation)
   - Takeoff: one foot (leap) vs two feet (jump/salto)
   - Quarter turn with hands → ROUNDOFF (Class 68)
```

---

## 📊 Test Results: Before vs After Enhancement

### Test Video: YouTube ID `-s9oIkWY8Rg`, Frames 75-80s (50 frames @ 10fps)

| Metric | Before Enhancement | After Enhancement |
|--------|-------------------|-------------------|
| **Correctly Classified** | Unknown (no prior test) | 20/50 (40%) |
| **Misclassified** | N/A | 10/50 (20%) |
| **Not Classified** | N/A | 20/50 (40% - batch failure) |
| **Switch Leap Detection** | ❌ Failed | ❌ Still failing (classified as Split) |
| **Flicflac Detection** | N/A | ✅ Correct (hands detected) |
| **Salto Detection** | N/A | ❌ Not tested (batch 3 failed) |

### Issues Remaining After Enhancement

1. **Switch Leap (Class 47) Still Misclassified:**
   - Frames 31-35: Should be "Switch Leap" (leg exchange)
   - **Actually classified as:** "Split Leap" (48)
   - **Reason:** AI not tracking leg changes across frames despite detailed instructions

2. **Batch 3 JSON Parsing Failure:**
   - Frames 21-30: No classification returned
   - **Expected:** Salto Backward Stretched (Class 60)
   - **Reason:** OpenAI response couldn't be parsed as JSON

3. **Transition Extension:**
   - Frames 36-40: Classified as "Split Leap" (wrong)
   - **Should be:** "transition" (standing/preparing)
   - **Reason:** AI extending previous element too long

---

## 🎯 What Worked Well

✅ **Flicflac Detection:**
- Frames 11-20: Correctly identified as "bb_flicflac_to_land_on_both_feet" (66)
- Frames 41-50: Correctly identified as "bb_flicflac_to_land_on_both_feet" (66)
- Hand contact detection working!

✅ **Split Leap Detection:**
- Frames 4-10: Correctly identified as "bb_split_leap_forward" (48)
- Proper sequence grouping (7 frames)

✅ **Transition Detection:**
- Frames 1-3: Correctly identified as "transition" (0)
- Good start/end boundary detection

✅ **Sequence Grouping:**
- Skills grouped correctly (not frame-by-frame jitter)
- Duration estimates reasonable (3-10 frames per skill)

---

## 💡 Recommended Next Steps

### 1. Enforce JSON-Only Output
Add to prompt:
```
OUTPUT FORMAT: You MUST return ONLY a JSON array. 
Do NOT include any explanatory text before or after the JSON.
Do NOT wrap in markdown code blocks.
```

### 2. Add Leg Exchange Emphasis (Even More!)
```
⚠️⚠️⚠️ SWITCH LEAP DETECTION CHECKLIST:
Before classifying as "split leap", verify:
□ Does the SAME leg stay front in ALL frames? → Split leap
□ Do the legs SWAP positions (front→back, back→front)? → Switch leap

If you see a leg change, it is ALWAYS a SWITCH LEAP (47), never a split leap!
```

### 3. Reduce Batch Size
- Current: 10 frames per batch
- Proposed: 5 frames per batch
- Reason: Less content = less chance of JSON parsing failure

### 4. Add Confidence Scores
```json
{
  "frame_start": 31,
  "frame_end": 35,
  "action": "bb_switch_leap_leap_forward_with_leg_change",
  "class_id": 47,
  "confidence": 0.85,
  "reasoning": "Legs exchange positions between frames 32-34"
}
```

### 5. Add Batch Retry Logic
- If JSON parsing fails, retry that batch 1-2 times
- Use exponential backoff
- Log failure reasons

---

## 📈 Impact Assessment

### Positive Impacts:
1. ✅ Clear categorization of all BB elements by sets
2. ✅ Explicit dance vs tumbling distinction
3. ✅ Detailed frame-by-frame leap instructions
4. ✅ Enhanced systematic logic with leg exchange emphasis

### Issues Identified:
1. ⚠️ Leg exchange still not detected reliably
2. ⚠️ JSON parsing fragility causing batch failures
3. ⚠️ Transition boundaries extending into skills

### Overall Assessment:
**Foundation is solid.** The prompt is now comprehensive and well-structured. The remaining issues are:
- **AI attention/reasoning** (not following leg exchange instructions)
- **Technical robustness** (JSON parsing, batch retries)
- **Batch size optimization** (smaller batches may help)

The enhanced prompt provides all the information needed - the challenge is getting the AI to **apply it consistently** across all frame sequences.

---

## 📁 Related Documentation

- [`CURRENT_PROMPT_STRUCTURE.md`](./CURRENT_PROMPT_STRUCTURE.md) - Complete prompt text
- [`TECHNICAL_ELEMENT_DISTINCTIONS.md`](./TECHNICAL_ELEMENT_DISTINCTIONS.md) - Hand contact & body position rules
- [`ENHANCED_PROMPT_ANALYSIS.md`](./ENHANCED_PROMPT_ANALYSIS.md) - Original sequence-based enhancement
- [`bb_element_guide.go`](./internal/services/bb_element_guide.go) - Technical reference code

---

## 🔬 Test Command

To test the enhanced prompt:

```bash
cd /Users/eishahemchand/meshTest

# Test with YouTube video (75-80 seconds)
curl -X POST http://localhost:5004/api/v1/classify/youtube \
  -H "Content-Type: application/json" \
  -d '{
    "url": "https://www.youtube.com/watch?v=-s9oIkWY8Rg&t=74s",
    "fps": 10,
    "start_time": 75,
    "end_time": 80,
    "auto_cleanup": false
  }' | python3 -m json.tool
```

---

**Date:** October 12, 2025  
**Version:** 2.0 (Leap/Tumbling Distinction Enhancement)  
**Status:** ✅ Deployed, ⚠️ Refinement Needed for Edge Cases

