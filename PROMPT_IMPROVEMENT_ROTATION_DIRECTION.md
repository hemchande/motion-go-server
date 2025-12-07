# Rotation Direction Detection - Prompt Improvement

## Issue Identified

**Test Video**: youtube_test_video.mp4  
**Frames 13-17**: Front Aerial misclassified as Aerial Cartwheel

**Problem**: Level 4 rotation direction detection needs better guidance to distinguish forward vs sideward rotation.

---

## Enhanced Rotation Direction Guidance

### To Add to Classification Prompt (After Line 550)

```markdown
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
🎯 ROTATION DIRECTION CHECKPOINT (Critical for Aerials & Saltos)
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

This is CRITICAL for distinguishing similar skills with different rotation directions.

FORWARD ROTATION:
  Visual Cues in Frame Sequence:
  • Frame N (Takeoff): Gymnast facing forward along beam
  • Frame N+1: Front leg kicks upward and FORWARD
  • Frame N+2: Body arches forward, legs split FRONT-to-BACK
  • Frame N+3: Upside down, facing original direction
  • Frame N+4: Lands facing SAME direction as takeoff
  
  Body Movement Pattern:
  • Head goes DOWN first, then forward
  • Chest faces DOWN during rotation
  • Legs create FRONT-BACK split (sagittal plane)
  • Landing maintains original facing direction
  
  Examples: Aerial Walkover Forward (64), Salto Forward (25, 63)

BACKWARD ROTATION:
  Visual Cues in Frame Sequence:
  • Frame N (Takeoff): Backward lean, arms back
  • Frame N+1: Back arches, head tilts back
  • Frame N+2: BACK goes down first
  • Frame N+3: Upside down, rotating backward
  • Frame N+4: Lands facing same direction
  
  Body Movement Pattern:
  • Back arches first
  • Head tilts back to look behind
  • Rotation goes "over the back"
  • Chest faces UP during rotation
  
  Examples: Salto Backward (60, 70), Flicflac (66, 67)

SIDEWARD ROTATION:
  Visual Cues in Frame Sequence:
  • Frame N (Takeoff): Gymnast turns SIDEWAYS to beam
  • Frame N+1: Lead leg swings LATERALLY (to the side)
  • Frame N+2: Body rotates on SIDE plane, legs split SIDE-to-SIDE
  • Frame N+3: Upside down with LATERAL orientation
  • Frame N+4: Lands in CROSS/PERPENDICULAR position (90° rotated)
  
  Body Movement Pattern:
  • Cartwheel-like motion
  • Legs move in CORONAL plane (side-to-side)
  • Body orientation changes 90°
  • Landing is perpendicular to takeoff
  
  Examples: Aerial Cartwheel (62), Salto Sideward (61)

⚠️⚠️⚠️ KEY DISTINCTION: FORWARD vs SIDEWARD ⚠️⚠️⚠️

FORWARD ROTATION (Walkover Pattern):
  ✓ Face points down
  ✓ Legs split front-back
  ✓ Lands facing SAME direction
  → Aerial Walkover Forward (Class 64)

SIDEWARD ROTATION (Cartwheel Pattern):
  ✓ Body turns sideways
  ✓ Legs split side-side
  ✓ Lands PERPENDICULAR (cross position)
  → Aerial Cartwheel (Class 62)

⚠️ COMMON MISTAKE:
Confusing forward aerial with aerial cartwheel. Always check:
1. Which way is the body facing during rotation?
2. Are legs split front-back or side-side?
3. Does landing orientation match takeoff?
```

---

## Enhanced Aerial Distinction Section

### To Replace/Enhance Lines 592-601

```markdown
AERIALS (No-hand elements) - ⚠️ CRITICAL: NO HANDS TOUCH BEAM:

AERIAL WALKOVER FORWARD (Class 64) - FORWARD rotation:
  Frame-by-frame identification:
  • Frame 1: Gymnast faces forward, front leg begins to lift
  • Frame 2: Front leg kicks up and FORWARD (not sideways!)
  • Frame 3: Body inverted, head down, facing FORWARD
  • Frame 4: Legs split FRONT-to-BACK (sagittal split)
  • Frame 5: Landing on one or both feet, facing SAME direction
  
  Key Identifiers:
  ✓ NO HANDS touch beam at any point
  ✓ Forward-facing rotation throughout
  ✓ Legs split front-back, not side-side
  ✓ Landing maintains forward orientation
  ✓ Resembles front walkover but without hands
  
  Progression: Forward approach → leg kick forward → forward rotation (NO HANDS) → land forward

AERIAL CARTWHEEL (Class 62) - SIDEWARD rotation:
  Frame-by-frame identification:
  • Frame 1: Gymnast turns SIDEWAYS relative to beam
  • Frame 2: Lead leg swings LATERALLY upward
  • Frame 3: Body inverted, rotating on SIDE plane
  • Frame 4: Legs split SIDE-to-SIDE (coronal split)
  • Frame 5: Lands in CROSS position (perpendicular to beam)
  
  Key Identifiers:
  ✓ NO HANDS touch beam at any point
  ✓ Side-facing rotation
  ✓ Legs pass overhead SIDEWAYS
  ✓ Landing is cross/perpendicular to starting position
  ✓ Resembles cartwheel but without hands
  
  Progression: Side approach → lateral leg swing → sideward rotation (NO HANDS) → cross landing

⚠️ DECISION TREE for AERIALS:

Step 1: Confirm NO hands touch beam
  → If hands touch, it's NOT an aerial (flicflac/handspring/roundoff)

Step 2: Check leg split direction in air (Frame N+2)
  → FRONT-to-BACK split = Forward rotation (Class 64)
  → SIDE-to-SIDE split = Sideward rotation (Class 62)

Step 3: Verify landing orientation
  → Faces SAME direction = Forward (Class 64)
  → Faces PERPENDICULAR = Sideward (Class 62)

Step 4: Final classification
  → Forward rotation + no hands = AERIAL WALKOVER FORWARD (64)
  → Sideward rotation + no hands = AERIAL CARTWHEEL (62)
```

---

## Self-Check Question to Add

### Insert in "FINAL SELF-CHECK" Section

```markdown
🔍 LEVEL 4 ROTATION DIRECTION CHECK:

For any rotating skill (salto, aerial, etc.), verify:

Question: "Which direction is the body rotating?"

Check Frame N+2 (mid-rotation):
  □ Is gymnast's face pointing forward? → FORWARD rotation
  □ Is gymnast's back showing? → BACKWARD rotation  
  □ Is gymnast sideways? → SIDEWARD rotation

Check Leg Position:
  □ Legs split FRONT-BACK (one leg forward, one back)? → FORWARD/BACKWARD
  □ Legs split SIDE-SIDE (both to sides)? → SIDEWARD

Check Landing (Frame N+4):
  □ Lands facing same direction as takeoff? → FORWARD or BACKWARD
  □ Lands perpendicular (90° rotated)? → SIDEWARD

Common Errors to Avoid:
  ❌ Confusing forward aerial (64) with aerial cartwheel (62)
     → Check: Are legs front-back or side-side?
  ❌ Confusing salto forward with salto backward
     → Check: Does head or back go down first?
```

---

## Testing Checklist

After implementing improvements, test with:

- [ ] Front aerial videos (should classify as Class 64)
- [ ] Aerial cartwheel videos (should classify as Class 62)
- [ ] Side salto videos (should classify as Class 61)
- [ ] Forward salto videos (should classify as Class 25, 63)
- [ ] Backward salto videos (should classify as Class 60, 70, etc.)

Expected Improvement:
- Rotation direction accuracy should increase from current baseline
- Maintain 100% hand contact detection accuracy
- Maintain temporal consistency

---

## Implementation Priority

**Priority**: High  
**Effort**: Medium (prompt update, no code changes)  
**Impact**: High (improves Level 4 detail accuracy)

**Recommended Action**: Implement in next classification prompt update.

---

**Date**: October 16, 2025  
**Trigger**: User feedback on youtube_test_video.mp4  
**Status**: Ready for implementation
























