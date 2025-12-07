package services

// ClassificationTaxonomy defines the hierarchical tree of thought for gymnastics action classification
// This follows a broad-to-specific approach across all gymnastics events

// Level 1: Event Type (Apparatus)
type EventType string

const (
	EventVault      EventType = "VT" // Vault
	EventFloor      EventType = "FX" // Floor Exercise
	EventBeam       EventType = "BB" // Balance Beam
	EventUnevenBars EventType = "UB" // Uneven Bars
	EventTransition EventType = "TR" // Transition/Non-skill movement
)

// Level 2: Element Category (Broad movement type)
type ElementCategory string

const (
	// Vault categories
	CategoryVaultEntry  ElementCategory = "vault_entry"
	CategoryVaultFlight ElementCategory = "vault_flight"

	// Floor/Beam shared categories
	CategoryDance    ElementCategory = "dance"    // Leaps, jumps, hops
	CategoryTurn     ElementCategory = "turn"     // Pivots and spins
	CategoryTumbling ElementCategory = "tumbling" // Acrobatic skills

	// Uneven Bars categories
	CategoryCircle       ElementCategory = "circle"        // Giant circles, clear circles
	CategoryRelease      ElementCategory = "release"       // Flight elements
	CategoryTransitionUB ElementCategory = "transition_ub" // Bar-to-bar transitions

	// Common categories
	CategoryDismount   ElementCategory = "dismount"   // Exit skills
	CategoryConnection ElementCategory = "connection" // Between elements
	CategoryTransition ElementCategory = "transition" // Non-skill movement
)

// Level 3: Movement Type (More specific classification)
type MovementType string

const (
	// Dance movement types
	MovementLeap MovementType = "leap"
	MovementJump MovementType = "jump"
	MovementHop  MovementType = "hop"

	// Turn types
	MovementTurnUpright  MovementType = "turn_upright"
	MovementTurnInverted MovementType = "turn_inverted"

	// Tumbling types
	MovementSalto      MovementType = "salto"      // No hand support
	MovementAerial     MovementType = "aerial"     // No hand support, continuous
	MovementHandspring MovementType = "handspring" // Hand support
	MovementFlicflac   MovementType = "flicflac"   // Back handspring
	MovementRoundoff   MovementType = "roundoff"   // Entry skill

	// Uneven bars types
	MovementGiantCircle   MovementType = "giant_circle"
	MovementClearCircle   MovementType = "clear_circle"
	MovementStalder       MovementType = "stalder"
	MovementFlightRelease MovementType = "flight_release"

	// Vault types
	MovementRoundoffEntry MovementType = "roundoff_entry"
	MovementSaltoVault    MovementType = "salto_vault"
)

// Level 4: Technical Details (Specific characteristics)
type TechnicalDetail struct {
	// Rotation properties
	RotationDirection string  // forward, backward, sideward
	RotationCount     float64 // 1.0, 1.5, 2.0, etc.

	// Body shape
	BodyShape string // tucked, piked, stretched, straddled

	// Twist properties
	TwistCount float64 // 0, 0.5, 1.0, 1.5, 2.0, 2.5, etc.

	// Support properties
	HandSupport bool
	TakeoffType string // one_foot, two_feet
	LandingType string // one_foot, two_feet, stepout

	// Dance-specific
	LegPosition string  // split, switch, ring, straddle, etc.
	TurnAmount  float64 // 0.25, 0.5, 1.0, 2.0, 3.0 (in full turns)
}

// ClassificationNode represents a node in the classification tree
type ClassificationNode struct {
	Level       int
	Event       EventType
	Category    ElementCategory
	Movement    MovementType
	Details     TechnicalDetail
	FineGymID   int    // Maps to FineGym class
	Description string // Human-readable description
}

// GetTaxonomyTree returns the complete hierarchical classification structure
func GetTaxonomyTree() map[int]*ClassificationNode {
	return map[int]*ClassificationNode{
		// VAULT (VT) - Classes 0-5
		0: {
			Level:    4,
			Event:    EventVault,
			Category: CategoryVaultFlight,
			Movement: MovementSaltoVault,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				TwistCount:        0.5,
				HandSupport:       true,
			},
			FineGymID:   0,
			Description: "VT: Roundoff → Flicflac → Stretched Salto Backward with 0.5 Turn",
		},
		4: {
			Level:    4,
			Event:    EventVault,
			Category: CategoryVaultFlight,
			Movement: MovementSaltoVault,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				TwistCount:        0.0,
				HandSupport:       true,
			},
			FineGymID:   4,
			Description: "VT: Roundoff → Flicflac → Stretched Salto Backward",
		},
		5: {
			Level:    4,
			Event:    EventVault,
			Category: CategoryVaultFlight,
			Movement: MovementSaltoVault,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				TwistCount:        0.0,
				HandSupport:       true,
			},
			FineGymID:   5,
			Description: "VT: Roundoff → Flicflac → Stretched Salto Backward Off",
		},

		// FLOOR EXERCISE (FX) - Dance Elements: Leaps (Classes 6-10)
		6: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryDance,
			Movement: MovementLeap,
			Details: TechnicalDetail{
				LegPosition: "switch_split",
				TurnAmount:  0.5,
				TakeoffType: "one_foot",
				LandingType: "one_foot",
			},
			FineGymID:   6,
			Description: "FX: Dance → Leap → Switch Leap with 0.5 Turn",
		},
		7: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryDance,
			Movement: MovementLeap,
			Details: TechnicalDetail{
				LegPosition: "switch_split",
				TurnAmount:  1.0,
				TakeoffType: "one_foot",
				LandingType: "one_foot",
			},
			FineGymID:   7,
			Description: "FX: Dance → Leap → Switch Leap with 1 Turn",
		},
		8: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryDance,
			Movement: MovementLeap,
			Details: TechnicalDetail{
				LegPosition: "split",
				TurnAmount:  1.0,
				TakeoffType: "one_foot",
				LandingType: "one_foot",
			},
			FineGymID:   8,
			Description: "FX: Dance → Leap → Split Leap with 1 Turn",
		},
		9: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryDance,
			Movement: MovementLeap,
			Details: TechnicalDetail{
				LegPosition: "split",
				TurnAmount:  1.5,
				TakeoffType: "one_foot",
				LandingType: "one_foot",
			},
			FineGymID:   9,
			Description: "FX: Dance → Leap → Split Leap with 1.5+ Turn",
		},
		10: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryDance,
			Movement: MovementLeap,
			Details: TechnicalDetail{
				LegPosition: "switch_cross",
				TakeoffType: "one_foot",
				LandingType: "one_foot",
			},
			FineGymID:   10,
			Description: "FX: Dance → Leap → Switch Leap with Leg Change to Cross",
		},

		// FLOOR EXERCISE (FX) - Dance Elements: Jumps (Classes 11-16)
		11: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryDance,
			Movement: MovementJump,
			Details: TechnicalDetail{
				LegPosition: "split",
				TurnAmount:  1.0,
				TakeoffType: "two_feet",
				LandingType: "two_feet",
			},
			FineGymID:   11,
			Description: "FX: Dance → Jump → Split Jump with 1 Turn",
		},
		12: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryDance,
			Movement: MovementJump,
			Details: TechnicalDetail{
				LegPosition: "split_180",
				TakeoffType: "two_feet",
				LandingType: "two_feet",
			},
			FineGymID:   12,
			Description: "FX: Dance → Jump → Split Jump 180° Parallel",
		},
		13: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryDance,
			Movement: MovementJump,
			Details: TechnicalDetail{
				LegPosition: "johnson",
				TurnAmount:  0.5,
				TakeoffType: "two_feet",
				LandingType: "two_feet",
			},
			FineGymID:   13,
			Description: "FX: Dance → Jump → Johnson with 0.5 Turn",
		},
		14: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryDance,
			Movement: MovementJump,
			Details: TechnicalDetail{
				LegPosition: "straddle_pike",
				TurnAmount:  1.0,
				TakeoffType: "two_feet",
				LandingType: "two_feet",
			},
			FineGymID:   14,
			Description: "FX: Dance → Jump → Straddle Pike/Side Split with 1 Turn",
		},
		15: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryDance,
			Movement: MovementLeap,
			Details: TechnicalDetail{
				LegPosition: "ring",
				TakeoffType: "one_foot",
				LandingType: "one_foot",
			},
			FineGymID:   15,
			Description: "FX: Dance → Leap → Switch Leap to Ring Position",
		},
		16: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryDance,
			Movement: MovementJump,
			Details: TechnicalDetail{
				LegPosition: "stag",
				TakeoffType: "two_feet",
				LandingType: "two_feet",
			},
			FineGymID:   16,
			Description: "FX: Dance → Jump → Stag Jump",
		},

		// FLOOR EXERCISE (FX) - Dance Elements: Turns (Classes 17-23)
		17: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTurn,
			Movement: MovementTurnUpright,
			Details: TechnicalDetail{
				TurnAmount:  2.0,
				LegPosition: "split_180_upward",
			},
			FineGymID:   17,
			Description: "FX: Dance → Turn → 2 Turn with Free Leg in 180° Split Upward",
		},
		18: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTurn,
			Movement: MovementTurnUpright,
			Details: TechnicalDetail{
				TurnAmount:  2.0,
				LegPosition: "tuck",
			},
			FineGymID:   18,
			Description: "FX: Dance → Turn → 2 Turn in Tuck Stand",
		},
		19: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTurn,
			Movement: MovementTurnUpright,
			Details: TechnicalDetail{
				TurnAmount:  3.0,
				LegPosition: "free_below_horizontal",
			},
			FineGymID:   19,
			Description: "FX: Dance → Turn → 3 Turn on One Leg",
		},
		20: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTurn,
			Movement: MovementTurnUpright,
			Details: TechnicalDetail{
				TurnAmount:  2.0,
				LegPosition: "free_below_horizontal",
			},
			FineGymID:   20,
			Description: "FX: Dance → Turn → 2 Turn on One Leg",
		},
		21: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTurn,
			Movement: MovementTurnUpright,
			Details: TechnicalDetail{
				TurnAmount:  1.0,
				LegPosition: "free_below_horizontal",
			},
			FineGymID:   21,
			Description: "FX: Dance → Turn → 1 Turn on One Leg",
		},
		22: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTurn,
			Movement: MovementTurnUpright,
			Details: TechnicalDetail{
				TurnAmount:  2.0,
				LegPosition: "heel_forward_horizontal",
			},
			FineGymID:   22,
			Description: "FX: Dance → Turn → 2+ Turn with Heel Forward at Horizontal",
		},
		23: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTurn,
			Movement: MovementTurnUpright,
			Details: TechnicalDetail{
				TurnAmount:  1.0,
				LegPosition: "heel_forward_horizontal",
			},
			FineGymID:   23,
			Description: "FX: Dance → Turn → 1 Turn with Heel Forward at Horizontal",
		},

		// FLOOR EXERCISE (FX) - Tumbling: Forward (Classes 24-30)
		24: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "forward",
				RotationCount:     2.0,
				BodyShape:         "tucked",
				TwistCount:        0.5,
				HandSupport:       false,
			},
			FineGymID:   24,
			Description: "FX: Tumbling → Salto → Arabian Double Salto Tucked",
		},
		25: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "forward",
				RotationCount:     1.0,
				BodyShape:         "tucked",
				TwistCount:        0.0,
				HandSupport:       false,
			},
			FineGymID:   25,
			Description: "FX: Tumbling → Salto → Salto Forward Tucked",
		},
		26: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementAerial,
			Details: TechnicalDetail{
				RotationDirection: "forward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				HandSupport:       false,
			},
			FineGymID:   26,
			Description: "FX: Tumbling → Aerial → Aerial Walkover Forward",
		},
		27: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "forward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				TwistCount:        2.0,
				HandSupport:       false,
			},
			FineGymID:   27,
			Description: "FX: Tumbling → Salto → Salto Forward Stretched with 2 Twist",
		},
		28: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "forward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				TwistCount:        1.0,
				HandSupport:       false,
			},
			FineGymID:   28,
			Description: "FX: Tumbling → Salto → Salto Forward Stretched with 1 Twist",
		},
		29: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "forward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				TwistCount:        1.5,
				HandSupport:       false,
			},
			FineGymID:   29,
			Description: "FX: Tumbling → Salto → Salto Forward Stretched with 1.5 Twist",
		},
		30: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "forward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				TwistCount:        0.0,
				HandSupport:       false,
			},
			FineGymID:   30,
			Description: "FX: Tumbling → Salto → Salto Forward Stretched",
		},

		// FLOOR EXERCISE (FX) - Tumbling: Backward (Classes 31-40)
		31: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     2.0,
				BodyShape:         "stretched",
				TwistCount:        0.0,
				HandSupport:       false,
			},
			FineGymID:   31,
			Description: "FX: Tumbling → Salto → Double Salto Backward Stretched",
		},
		32: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				TwistCount:        3.0,
				HandSupport:       false,
			},
			FineGymID:   32,
			Description: "FX: Tumbling → Salto → Salto Backward Stretched with 3 Twist",
		},
		33: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				TwistCount:        2.0,
				HandSupport:       false,
			},
			FineGymID:   33,
			Description: "FX: Tumbling → Salto → Salto Backward Stretched with 2 Twist",
		},
		34: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				TwistCount:        2.5,
				HandSupport:       false,
			},
			FineGymID:   34,
			Description: "FX: Tumbling → Salto → Salto Backward Stretched with 2.5 Twist",
		},
		35: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				TwistCount:        1.5,
				HandSupport:       false,
			},
			FineGymID:   35,
			Description: "FX: Tumbling → Salto → Salto Backward Stretched with 1.5 Twist",
		},
		36: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     2.0,
				BodyShape:         "tucked",
				TwistCount:        2.0,
				HandSupport:       false,
			},
			FineGymID:   36,
			Description: "FX: Tumbling → Salto → Double Salto Backward Tucked with 2 Twist",
		},
		37: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     2.0,
				BodyShape:         "tucked",
				TwistCount:        1.0,
				HandSupport:       false,
			},
			FineGymID:   37,
			Description: "FX: Tumbling → Salto → Double Salto Backward Tucked with 1 Twist",
		},
		38: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     2.0,
				BodyShape:         "tucked",
				TwistCount:        0.0,
				HandSupport:       false,
			},
			FineGymID:   38,
			Description: "FX: Tumbling → Salto → Double Salto Backward Tucked",
		},
		39: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     2.0,
				BodyShape:         "piked",
				TwistCount:        1.0,
				HandSupport:       false,
			},
			FineGymID:   39,
			Description: "FX: Tumbling → Salto → Double Salto Backward Piked with 1 Twist",
		},
		40: {
			Level:    4,
			Event:    EventFloor,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     2.0,
				BodyShape:         "piked",
				TwistCount:        0.0,
				HandSupport:       false,
			},
			FineGymID:   40,
			Description: "FX: Tumbling → Salto → Double Salto Backward Piked",
		},

		// BALANCE BEAM (BB) - Dance Elements: Leaps and Jumps (Classes 41-52)
		41: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDance,
			Movement: MovementLeap,
			Details: TechnicalDetail{
				LegPosition: "sissone_180_diagonal",
				TakeoffType: "one_foot",
				LandingType: "one_foot",
			},
			FineGymID:   41,
			Description: "BB: Dance → Leap → Sissone 180° Diagonal",
		},
		42: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDance,
			Movement: MovementJump,
			Details: TechnicalDetail{
				LegPosition: "split",
				TurnAmount:  0.5,
				TakeoffType: "two_feet",
				LandingType: "two_feet",
			},
			FineGymID:   42,
			Description: "BB: Dance → Jump → Split Jump with 0.5 Turn Side",
		},
		43: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDance,
			Movement: MovementJump,
			Details: TechnicalDetail{
				LegPosition: "split",
				TakeoffType: "two_feet",
				LandingType: "two_feet",
			},
			FineGymID:   43,
			Description: "BB: Dance → Jump → Split Jump",
		},
		44: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDance,
			Movement: MovementJump,
			Details: TechnicalDetail{
				LegPosition: "straddle_pike",
				TakeoffType: "two_feet",
				LandingType: "two_feet",
			},
			FineGymID:   44,
			Description: "BB: Dance → Jump → Straddle Pike / Side Split Jump",
		},
		45: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDance,
			Movement: MovementJump,
			Details: TechnicalDetail{
				LegPosition: "ring",
				TakeoffType: "two_feet",
				LandingType: "two_feet",
			},
			FineGymID:   45,
			Description: "BB: Dance → Jump → Split Ring Jump",
		},
		46: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDance,
			Movement: MovementLeap,
			Details: TechnicalDetail{
				LegPosition: "switch",
				TurnAmount:  0.5,
				TakeoffType: "one_foot",
				LandingType: "one_foot",
			},
			FineGymID:   46,
			Description: "BB: Dance → Leap → Switch Leap with 0.5 Turn",
		},
		47: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDance,
			Movement: MovementLeap,
			Details: TechnicalDetail{
				LegPosition: "switch",
				TakeoffType: "one_foot",
				LandingType: "one_foot",
			},
			FineGymID:   47,
			Description: "BB: Dance → Leap → Switch Leap (Leg Change)",
		},
		48: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDance,
			Movement: MovementLeap,
			Details: TechnicalDetail{
				LegPosition: "split",
				TakeoffType: "one_foot",
				LandingType: "one_foot",
			},
			FineGymID:   48,
			Description: "BB: Dance → Leap → Split Leap Forward",
		},
		49: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDance,
			Movement: MovementLeap,
			Details: TechnicalDetail{
				LegPosition: "johnson",
				TurnAmount:  0.25,
				TakeoffType: "one_foot",
				LandingType: "one_foot",
			},
			FineGymID:   49,
			Description: "BB: Dance → Leap → Johnson with 0.25 Turn",
		},
		50: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDance,
			Movement: MovementLeap,
			Details: TechnicalDetail{
				LegPosition: "ring",
				TakeoffType: "one_foot",
				LandingType: "one_foot",
			},
			FineGymID:   50,
			Description: "BB: Dance → Leap → Switch Leap to Ring Position",
		},
		51: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDance,
			Movement: MovementJump,
			Details: TechnicalDetail{
				LegPosition: "sheep",
				TakeoffType: "two_feet",
				LandingType: "two_feet",
			},
			FineGymID:   51,
			Description: "BB: Dance → Jump → Sheep Jump",
		},
		52: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDance,
			Movement: MovementHop,
			Details: TechnicalDetail{
				LegPosition: "wolf",
				TakeoffType: "one_foot",
				LandingType: "one_foot",
			},
			FineGymID:   52,
			Description: "BB: Dance → Hop → Wolf Hop",
		},

		// BALANCE BEAM (BB) - Turns (Classes 53-56)
		53: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTurn,
			Movement: MovementTurnUpright,
			Details: TechnicalDetail{
				TurnAmount:  1.0,
				LegPosition: "heel_forward_horizontal",
			},
			FineGymID:   53,
			Description: "BB: Dance → Turn → 1 Turn with Heel Forward at Horizontal",
		},
		54: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTurn,
			Movement: MovementTurnUpright,
			Details: TechnicalDetail{
				TurnAmount:  2.0,
				LegPosition: "free_below_horizontal",
			},
			FineGymID:   54,
			Description: "BB: Dance → Turn → 2 Turn on One Leg",
		},
		55: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTurn,
			Movement: MovementTurnUpright,
			Details: TechnicalDetail{
				TurnAmount:  1.0,
				LegPosition: "free_below_horizontal",
			},
			FineGymID:   55,
			Description: "BB: Dance → Turn → 1 Turn on One Leg",
		},
		56: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTurn,
			Movement: MovementTurnUpright,
			Details: TechnicalDetail{
				TurnAmount:  2.0,
				LegPosition: "tuck",
			},
			FineGymID:   56,
			Description: "BB: Dance → Turn → 2 Turn in Tuck Stand",
		},

		// BALANCE BEAM (BB) - Tumbling: Saltos (Classes 57-64, 69-73)
		57: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     1.0,
				BodyShape:         "tucked",
				TwistCount:        1.0,
				HandSupport:       false,
			},
			FineGymID:   57,
			Description: "BB: Tumbling → Salto → Salto Backward Tucked with 1 Twist",
		},
		59: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				LandingType:       "stepout",
				HandSupport:       false,
			},
			FineGymID:   59,
			Description: "BB: Tumbling → Salto → Salto Backward Stretched Stepout",
		},
		60: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				LandingType:       "two_feet",
				HandSupport:       false,
			},
			FineGymID:   60,
			Description: "BB: Tumbling → Salto → Salto Backward Stretched",
		},
		61: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "sideward",
				RotationCount:     1.0,
				BodyShape:         "tucked",
				TakeoffType:       "one_foot",
				HandSupport:       false,
			},
			FineGymID:   61,
			Description: "BB: Tumbling → Salto → Salto Sideward Tucked",
		},
		62: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTumbling,
			Movement: MovementAerial,
			Details: TechnicalDetail{
				RotationDirection: "sideward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				HandSupport:       false,
			},
			FineGymID:   62,
			Description: "BB: Tumbling → Aerial → Free Aerial Cartwheel",
		},
		63: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "forward",
				RotationCount:     1.0,
				BodyShape:         "tucked",
				HandSupport:       false,
			},
			FineGymID:   63,
			Description: "BB: Tumbling → Salto → Salto Forward Tucked to Cross Stand",
		},
		64: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTumbling,
			Movement: MovementAerial,
			Details: TechnicalDetail{
				RotationDirection: "forward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				HandSupport:       false,
			},
			FineGymID:   64,
			Description: "BB: Tumbling → Aerial → Free Aerial Walkover Forward",
		},

		// BALANCE BEAM (BB) - Tumbling: Handsprings (Classes 65-68)
		65: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTumbling,
			Movement: MovementFlicflac,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				TakeoffType:       "two_feet",
				TwistCount:        0.5,
				HandSupport:       true,
			},
			FineGymID:   65,
			Description: "BB: Tumbling → Handspring → Jump Backward Flicflac with 0.5 Twist",
		},
		66: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTumbling,
			Movement: MovementFlicflac,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				LandingType:       "two_feet",
				HandSupport:       true,
			},
			FineGymID:   66,
			Description: "BB: Tumbling → Handspring → Flicflac to Both Feet",
		},
		67: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTumbling,
			Movement: MovementFlicflac,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				LandingType:       "stepout",
				HandSupport:       true,
			},
			FineGymID:   67,
			Description: "BB: Tumbling → Handspring → Flicflac with Stepout",
		},
		68: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTumbling,
			Movement: MovementRoundoff,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				TurnAmount:        0.25,
				HandSupport:       true,
			},
			FineGymID:   68,
			Description: "BB: Tumbling → Handspring → Roundoff",
		},

		// BALANCE BEAM (BB) - Dismounts (Classes 69-73)
		69: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDismount,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     2.0,
				BodyShape:         "tucked",
				HandSupport:       false,
			},
			FineGymID:   69,
			Description: "BB: Dismount → Salto → Double Salto Backward Tucked",
		},
		70: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryTumbling,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     1.0,
				BodyShape:         "tucked",
				HandSupport:       false,
			},
			FineGymID:   70,
			Description: "BB: Tumbling → Salto → Salto Backward Tucked",
		},
		71: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDismount,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     2.0,
				BodyShape:         "piked",
				HandSupport:       false,
			},
			FineGymID:   71,
			Description: "BB: Dismount → Salto → Double Salto Backward Piked",
		},
		72: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDismount,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				TwistCount:        2.0,
				HandSupport:       false,
			},
			FineGymID:   72,
			Description: "BB: Dismount → Salto → Salto Backward Stretched with 2 Twist",
		},
		73: {
			Level:    4,
			Event:    EventBeam,
			Category: CategoryDismount,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     1.0,
				BodyShape:         "stretched",
				TwistCount:        2.5,
				HandSupport:       false,
			},
			FineGymID:   73,
			Description: "BB: Dismount → Salto → Salto Backward Stretched with 2.5 Twist",
		},

		// UNEVEN BARS (UB) - Circles (Classes 74-88)
		74: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementClearCircle,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				BodyShape:         "pike_sole",
				TurnAmount:        1.0,
			},
			FineGymID:   74,
			Description: "UB: Circle → Clear Circle → Pike Sole Circle Backward with 1 Turn to Handstand",
		},
		75: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementClearCircle,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				BodyShape:         "pike_sole",
				TurnAmount:        0.5,
			},
			FineGymID:   75,
			Description: "UB: Circle → Clear Circle → Pike Sole Circle Backward with 0.5 Turn to Handstand",
		},
		76: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementClearCircle,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				BodyShape:         "pike_sole",
			},
			FineGymID:   76,
			Description: "UB: Circle → Clear Circle → Pike Sole Circle Backward to Handstand",
		},
		77: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementGiantCircle,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				TurnAmount:        1.0,
			},
			FineGymID:   77,
			Description: "UB: Circle → Giant Circle → Giant Circle Backward with 1 Turn to Handstand",
		},
		78: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementGiantCircle,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				TurnAmount:        0.5,
			},
			FineGymID:   78,
			Description: "UB: Circle → Giant Circle → Giant Circle Backward with 0.5 Turn to Handstand",
		},
		79: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementGiantCircle,
			Details: TechnicalDetail{
				RotationDirection: "backward",
			},
			FineGymID:   79,
			Description: "UB: Circle → Giant Circle → Giant Circle Backward",
		},
		80: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementGiantCircle,
			Details: TechnicalDetail{
				RotationDirection: "forward",
				TurnAmount:        1.0,
			},
			FineGymID:   80,
			Description: "UB: Circle → Giant Circle → Giant Circle Forward with 1 Turn on One Arm",
		},
		81: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementGiantCircle,
			Details: TechnicalDetail{
				RotationDirection: "forward",
				TurnAmount:        0.5,
			},
			FineGymID:   81,
			Description: "UB: Circle → Giant Circle → Giant Circle Forward with 0.5 Turn to Handstand",
		},
		82: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementGiantCircle,
			Details: TechnicalDetail{
				RotationDirection: "forward",
			},
			FineGymID:   82,
			Description: "UB: Circle → Giant Circle → Giant Circle Forward",
		},
		83: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementClearCircle,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				BodyShape:         "clear_hip",
			},
			FineGymID:   83,
			Description: "UB: Circle → Clear Circle → Clear Hip Circle Backward to Handstand",
		},
		84: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementClearCircle,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				BodyShape:         "clear_pike",
				TurnAmount:        1.0,
			},
			FineGymID:   84,
			Description: "UB: Circle → Clear Circle → Clear Pike Circle Backward with 1 Turn to Handstand",
		},
		85: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementClearCircle,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				BodyShape:         "clear_pike",
				TurnAmount:        0.5,
			},
			FineGymID:   85,
			Description: "UB: Circle → Clear Circle → Clear Pike Circle Backward with 0.5 Turn to Handstand",
		},
		86: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementClearCircle,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				BodyShape:         "clear_pike",
			},
			FineGymID:   86,
			Description: "UB: Circle → Clear Circle → Clear Pike Circle Backward to Handstand",
		},
		87: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementStalder,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				TurnAmount:        1.0,
			},
			FineGymID:   87,
			Description: "UB: Circle → Stalder → Stalder Backward with 1 Turn to Handstand",
		},
		88: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryCircle,
			Movement: MovementStalder,
			Details: TechnicalDetail{
				RotationDirection: "backward",
			},
			FineGymID:   88,
			Description: "UB: Circle → Stalder → Stalder Backward to Handstand",
		},

		// UNEVEN BARS (UB) - Releases and Transitions (Classes 89-95)
		89: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryRelease,
			Movement: MovementFlightRelease,
			Details: TechnicalDetail{
				RotationDirection: "counter_straddle",
			},
			FineGymID:   89,
			Description: "UB: Release → Flight → Counter Straddle over High Bar to Hang",
		},
		90: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryRelease,
			Movement: MovementFlightRelease,
			Details: TechnicalDetail{
				RotationDirection: "counter_piked",
			},
			FineGymID:   90,
			Description: "UB: Release → Flight → Counter Piked over High Bar to Hang",
		},
		91: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryRelease,
			Movement: MovementFlightRelease,
			Details: TechnicalDetail{
				RotationDirection: "forward",
				BodyShape:         "stretched",
			},
			FineGymID:   91,
			Description: "UB: Release → Flight → Swing Backward Salto Forward Stretched",
		},
		92: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryRelease,
			Movement: MovementFlightRelease,
			Details: TechnicalDetail{
				RotationDirection: "forward",
				BodyShape:         "piked",
			},
			FineGymID:   92,
			Description: "UB: Release → Flight → Swing Backward Salto Forward Piked to Hang",
		},
		93: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryRelease,
			Movement: MovementFlightRelease,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				BodyShape:         "stretched",
			},
			FineGymID:   93,
			Description: "UB: Release → Flight → Swing Forward Salto Backward Stretched",
		},
		94: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryTransitionUB,
			Movement: MovementFlightRelease,
			Details: TechnicalDetail{
				RotationDirection: "high_to_low",
			},
			FineGymID:   94,
			Description: "UB: Transition → Flight → Transition from High Bar to Low Bar",
		},
		95: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryTransitionUB,
			Movement: MovementFlightRelease,
			Details: TechnicalDetail{
				RotationDirection: "low_to_high",
			},
			FineGymID:   95,
			Description: "UB: Transition → Flight → Transition from Low Bar to High Bar",
		},

		// UNEVEN BARS (UB) - Dismounts (Classes 96-98)
		96: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryDismount,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     2.0,
				BodyShape:         "tucked",
				TwistCount:        1.0,
			},
			FineGymID:   96,
			Description: "UB: Dismount → Salto → Double Salto Backward Tucked with 1 Twist",
		},
		97: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryDismount,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "forward",
				RotationCount:     2.0,
				BodyShape:         "tucked",
			},
			FineGymID:   97,
			Description: "UB: Dismount → Salto → Double Salto Forward Tucked",
		},
		98: {
			Level:    4,
			Event:    EventUnevenBars,
			Category: CategoryDismount,
			Movement: MovementSalto,
			Details: TechnicalDetail{
				RotationDirection: "backward",
				RotationCount:     2.0,
				BodyShape:         "stretched",
			},
			FineGymID:   98,
			Description: "UB: Dismount → Salto → Double Salto Backward Stretched",
		},
	}
}

// GetCategoryTree returns categories organized by event
func GetCategoryTree() map[EventType][]ElementCategory {
	return map[EventType][]ElementCategory{
		EventVault: {
			CategoryVaultEntry,
			CategoryVaultFlight,
		},
		EventFloor: {
			CategoryDance,
			CategoryTurn,
			CategoryTumbling,
		},
		EventBeam: {
			CategoryDance,
			CategoryTurn,
			CategoryTumbling,
			CategoryDismount,
		},
		EventUnevenBars: {
			CategoryCircle,
			CategoryRelease,
			CategoryTransitionUB,
			CategoryDismount,
		},
		EventTransition: {
			CategoryTransition,
		},
	}
}

// GetMovementTypes returns movement types organized by category
func GetMovementTypes() map[ElementCategory][]MovementType {
	return map[ElementCategory][]MovementType{
		CategoryDance: {
			MovementLeap,
			MovementJump,
			MovementHop,
		},
		CategoryTurn: {
			MovementTurnUpright,
			MovementTurnInverted,
		},
		CategoryTumbling: {
			MovementSalto,
			MovementAerial,
			MovementHandspring,
			MovementFlicflac,
			MovementRoundoff,
		},
		CategoryCircle: {
			MovementGiantCircle,
			MovementClearCircle,
			MovementStalder,
		},
		CategoryRelease: {
			MovementFlightRelease,
		},
		CategoryDismount: {
			MovementSalto,
		},
	}
}

