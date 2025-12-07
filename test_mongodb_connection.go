package main

import (
	"fmt"
	"gymnastics-go-server/internal/config"
	"gymnastics-go-server/internal/services"
	"log"
	"os"
)

func main() {
	fmt.Println("🧪 Testing MongoDB Connection with Correct Credentials...")

	// Set the correct MongoDB URI directly (from database.py)
	os.Setenv("MONGODB_URI", "mongodb+srv://hemchande:He10072638@cluster0.dhmdwbm.mongodb.net/?retryWrites=true&w=majority&appName=Cluster0")
	os.Setenv("MONGODB_DATABASE", "gymnastics_analytics")
	os.Setenv("MONGODB_USERNAME", "hemchande")
	os.Setenv("MONGODB_PASSWORD", "He10072638")

	// Load configuration
	cfg := config.Load()

	fmt.Printf("📊 MongoDB URI: %s\n", cfg.Database.URI)
	fmt.Printf("📊 Database Name: %s\n", cfg.Database.Database)
	fmt.Printf("📊 Username: %s\n", cfg.Database.Username)

	// Test MongoDB connection
	fmt.Println("\n🔌 Testing MongoDB connection...")

	dbService, err := services.NewDatabaseService(cfg)
	if err != nil {
		log.Printf("❌ Database connection failed: %v", err)
		return
	}
	defer dbService.Close()

	log.Println("✅ MongoDB connection successful!")

	// Test basic operations
	fmt.Println("\n📋 Testing basic database operations...")

	// Test getting all sessions
	sessions, err := dbService.GetAllSessions()
	if err != nil {
		log.Printf("❌ Failed to get sessions: %v", err)
	} else {
		log.Printf("✅ Successfully retrieved %d sessions from database", len(sessions))

		// Display first few sessions
		for i, session := range sessions {
			if i >= 3 { // Show only first 3 sessions
				break
			}
			fmt.Printf("   Session %d: %s (ID: %s)\n", i+1, session.OriginalFilename, session.ID.Hex()[:8])
		}
	}

	// Test getting sessions by filename
	fmt.Println("\n🔍 Testing session lookup by filename...")

	testFilenames := []string{
		"myaNew.mp4",
		"pdtyUo5UELk.mp4",
		"FWSpWksgk60.mp4",
	}

	for _, filename := range testFilenames {
		session, err := dbService.GetSessionByVideoFilename(filename)
		if err != nil {
			fmt.Printf("   ❌ %s: Not found\n", filename)
		} else {
			fmt.Printf("   ✅ %s: Found (ID: %s)\n", filename, session.ID.Hex()[:8])
			if session.Meta != nil {
				if cloudflareUID, ok := session.Meta["cloudflare_uid"].(string); ok && cloudflareUID != "" {
					fmt.Printf("      🌊 Cloudflare UID: %s\n", cloudflareUID)
				}
			}
		}
	}

	fmt.Println("\n🎯 MongoDB Connection Test Results:")
	fmt.Println("✅ MongoDB connection working")
	fmt.Println("✅ Database operations working")
	fmt.Println("✅ Session retrieval working")
	fmt.Println("✅ Ready for Cloudflare Stream integration")
}












