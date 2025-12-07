// Package main demonstrates the Tree of Thought hierarchical classification system
package main

import (
	"encoding/json"
	"fmt"
	"log"

	"gymnastics-go-server/internal/services"
)

// main demonstrates the hierarchical classification structure
func main() {
	fmt.Println("🌳 Tree of Thought Gymnastics Classification Demo")
	fmt.Println(string(make([]byte, 80)) + "\n")

	// Get the taxonomy tree
	taxonomyTree := services.GetTaxonomyTree()
	fmt.Printf("📊 Total classification nodes in taxonomy: %d\n\n", len(taxonomyTree))

	// Test 1: Show hierarchical structure for beam skills
	fmt.Println("Test 1: Balance Beam Skill Hierarchy")
	fmt.Println(string(make([]byte, 80)))
	demonstrateBeamSkillHierarchy(taxonomyTree)
	fmt.Println()

	// Test 2: Show hierarchical structure for floor skills
	fmt.Println("Test 2: Floor Exercise Skill Hierarchy")
	fmt.Println(string(make([]byte, 80)))
	demonstrateFloorSkillHierarchy(taxonomyTree)
	fmt.Println()

	// Test 3: Show hierarchical structure for uneven bars
	fmt.Println("Test 3: Uneven Bars Skill Hierarchy")
	fmt.Println(string(make([]byte, 80)))
	demonstrateUnevenBarsHierarchy(taxonomyTree)
	fmt.Println()

	// Test 4: Demonstrate category tree
	fmt.Println("Test 4: Event Category Tree")
	fmt.Println(string(make([]byte, 80)))
	demonstrateCategoryTree()
	fmt.Println()

	// Test 5: Demonstrate movement types
	fmt.Println("Test 5: Movement Type Mapping")
	fmt.Println(string(make([]byte, 80)))
	demonstrateMovementTypes()
	fmt.Println()

	// Test 6: Critical decision points
	fmt.Println("Test 6: Critical Decision Points")
	fmt.Println(string(make([]byte, 80)))
	demonstrateCriticalDecisionPoints(taxonomyTree)
	fmt.Println()

	fmt.Println("✅ Tree of Thought Classification Demo Complete!")
}

// demonstrateBeamSkillHierarchy shows the hierarchical structure for balance beam skills
func demonstrateBeamSkillHierarchy(tree map[int]*services.ClassificationNode) {
	// Select representative beam skills
	beamSkills := []int{48, 70, 66, 68, 69} // Split leap, salto, flicflac, roundoff, double salto

	for _, classID := range beamSkills {
		if node, exists := tree[classID]; exists {
			fmt.Printf("\nClass %d: %s\n", classID, node.Description)
			fmt.Printf("  Level 1 (Event):    %s\n", node.Event)
			fmt.Printf("  Level 2 (Category): %s\n", node.Category)
			fmt.Printf("  Level 3 (Movement): %s\n", node.Movement)
			fmt.Printf("  Level 4 (Details):\n")
			printTechnicalDetails(node.Details)
		}
	}
}

// demonstrateFloorSkillHierarchy shows the hierarchical structure for floor exercise skills
func demonstrateFloorSkillHierarchy(tree map[int]*services.ClassificationNode) {
	// Select representative floor skills
	floorSkills := []int{8, 20, 38, 33, 26} // Split leap with turn, 2-turn, double salto, salto with twist, aerial

	for _, classID := range floorSkills {
		if node, exists := tree[classID]; exists {
			fmt.Printf("\nClass %d: %s\n", classID, node.Description)
			fmt.Printf("  Level 1 (Event):    %s\n", node.Event)
			fmt.Printf("  Level 2 (Category): %s\n", node.Category)
			fmt.Printf("  Level 3 (Movement): %s\n", node.Movement)
			fmt.Printf("  Level 4 (Details):\n")
			printTechnicalDetails(node.Details)
		}
	}
}

// demonstrateUnevenBarsHierarchy shows the hierarchical structure for uneven bars skills
func demonstrateUnevenBarsHierarchy(tree map[int]*services.ClassificationNode) {
	// Select representative uneven bars skills
	ubSkills := []int{79, 86, 95, 98} // Giant circle, clear pike circle, transition, dismount

	for _, classID := range ubSkills {
		if node, exists := tree[classID]; exists {
			fmt.Printf("\nClass %d: %s\n", classID, node.Description)
			fmt.Printf("  Level 1 (Event):    %s\n", node.Event)
			fmt.Printf("  Level 2 (Category): %s\n", node.Category)
			fmt.Printf("  Level 3 (Movement): %s\n", node.Movement)
			fmt.Printf("  Level 4 (Details):\n")
			printTechnicalDetails(node.Details)
		}
	}
}

// demonstrateCategoryTree shows categories organized by event
func demonstrateCategoryTree() {
	categoryTree := services.GetCategoryTree()

	for event, categories := range categoryTree {
		fmt.Printf("\nEvent: %s\n", event)
		fmt.Println("  Categories:")
		for _, category := range categories {
			fmt.Printf("    - %s\n", category)
		}
	}
}

// demonstrateMovementTypes shows movement types organized by category
func demonstrateMovementTypes() {
	movementTypes := services.GetMovementTypes()

	for category, movements := range movementTypes {
		fmt.Printf("\nCategory: %s\n", category)
		fmt.Println("  Movement Types:")
		for _, movement := range movements {
			fmt.Printf("    - %s\n", movement)
		}
	}
}

// demonstrateCriticalDecisionPoints highlights important distinctions
func demonstrateCriticalDecisionPoints(tree map[int]*services.ClassificationNode) {
	fmt.Println("\n1. Hand Contact Distinction (Balance Beam Tumbling):")
	fmt.Println("   This is THE most critical distinction!\n")

	// Salto (no hands)
	if node, exists := tree[70]; exists {
		fmt.Printf("   NO HANDS: Class %d - %s\n", 70, node.Description)
		fmt.Printf("   ├─ Hand Support: %v\n", node.Details.HandSupport)
		fmt.Printf("   └─ Movement Type: %s (purely aerial)\n\n", node.Movement)
	}

	// Flicflac (with hands)
	if node, exists := tree[66]; exists {
		fmt.Printf("   WITH HANDS: Class %d - %s\n", 66, node.Description)
		fmt.Printf("   ├─ Hand Support: %v\n", node.Details.HandSupport)
		fmt.Printf("   └─ Movement Type: %s (hands touch beam)\n\n", node.Movement)
	}

	fmt.Println("2. Leg Exchange Distinction (Leaps):")
	fmt.Println("   Critical for distinguishing split leaps from switch leaps!\n")

	// Split leap (no exchange)
	if node, exists := tree[48]; exists {
		fmt.Printf("   NO LEG EXCHANGE: Class %d - %s\n", 48, node.Description)
		fmt.Printf("   ├─ Leg Position: %s\n", node.Details.LegPosition)
		fmt.Printf("   └─ Same leg stays front throughout\n")
	}
	fmt.Println()

	// Switch leap (with exchange)
	if node, exists := tree[47]; exists {
		fmt.Printf("   WITH LEG EXCHANGE: Class %d - %s\n", 47, node.Description)
		fmt.Printf("   ├─ Leg Position: %s\n", node.Details.LegPosition)
		fmt.Printf("   └─ Legs exchange positions mid-air\n")
	}
	fmt.Println()

	fmt.Println("3. Body Shape Distinction (Saltos):")
	fmt.Println("   Critical for identifying specific salto types!\n")

	// Tucked salto
	if node, exists := tree[70]; exists {
		fmt.Printf("   TUCKED: Class %d - %s\n", 70, node.Description)
		fmt.Printf("   ├─ Body Shape: %s\n", node.Details.BodyShape)
		fmt.Printf("   └─ Knees bent 90°+, compact ball\n")
	}
	fmt.Println()

	// Stretched salto
	if node, exists := tree[60]; exists {
		fmt.Printf("   STRETCHED: Class %d - %s\n", 60, node.Description)
		fmt.Printf("   ├─ Body Shape: %s\n", node.Details.BodyShape)
		fmt.Printf("   └─ Fully extended, straight line\n")
	}
	fmt.Println()

	// Piked salto
	if node, exists := tree[71]; exists {
		fmt.Printf("   PIKED: Class %d - %s\n", 71, node.Description)
		fmt.Printf("   ├─ Body Shape: %s\n", node.Details.BodyShape)
		fmt.Printf("   └─ Hips bent, legs straight (V-shape)\n")
	}
	fmt.Println()

	fmt.Println("4. Rotation Count Distinction:")
	fmt.Println("   Distinguishes single from double saltos!\n")

	// Single salto
	if node, exists := tree[70]; exists {
		fmt.Printf("   SINGLE: Class %d - %s\n", 70, node.Description)
		fmt.Printf("   ├─ Rotation Count: %.1f (360°)\n", node.Details.RotationCount)
		fmt.Printf("   └─ Duration: 6-10 frames @ 10fps\n")
	}
	fmt.Println()

	// Double salto
	if node, exists := tree[69]; exists {
		fmt.Printf("   DOUBLE: Class %d - %s\n", 69, node.Description)
		fmt.Printf("   ├─ Rotation Count: %.1f (720°)\n", node.Details.RotationCount)
		fmt.Printf("   └─ Duration: 10-16 frames @ 10fps\n")
	}
}

// printTechnicalDetails prints the technical details in a formatted way
func printTechnicalDetails(details services.TechnicalDetail) {
	detailsJSON, err := json.MarshalIndent(details, "    ", "  ")
	if err != nil {
		log.Printf("Error marshaling details: %v", err)
		return
	}
	fmt.Printf("    %s\n", string(detailsJSON))
}
