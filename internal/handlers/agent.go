package handlers

import (
	"log"
	"net/http"
	"os/exec"

	"gymnastics-go-server/internal/services"

	"github.com/gin-gonic/gin"
)

// AgentHandler handles agent worker requests
type AgentHandler struct {
	dbService services.DatabaseServiceInterface
}

// NewAgentHandler creates a new agent handler
func NewAgentHandler(dbService services.DatabaseServiceInterface) *AgentHandler {
	return &AgentHandler{
		dbService: dbService,
	}
}

// TriggerAgentForSession handles POST /api/v1/agent/session/:session_id
func (h *AgentHandler) TriggerAgentForSession(c *gin.Context) {
	sessionID := c.Param("session_id")

	if sessionID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "session_id is required",
		})
		return
	}

	// Run agent worker asynchronously (non-blocking)
	go func(sid string) {
		log.Printf("🤖 Starting async agent processing for session: %s", sid)
		
		// Call Python agent script
		cmd := exec.Command("python3", "run_agent_standalone.py", sid)
		output, err := cmd.CombinedOutput()
		
		if err != nil {
			log.Printf("❌ Agent processing failed for session %s: %v", sid, err)
			log.Printf("   Output: %s", string(output))
		} else {
			log.Printf("✅ Agent insights generated for session: %s", sid)
		}
	}(sessionID)

	// Return immediately (async response)
	c.JSON(http.StatusAccepted, gin.H{
		"status":     "processing",
		"session_id": sessionID,
		"message":    "Agent processing started. Insights will be available shortly.",
	})
}

// ProcessPendingSessions handles POST /api/v1/agent/process-pending
func (h *AgentHandler) ProcessPendingSessions(c *gin.Context) {
	log.Println("🤖 Processing all pending sessions with agent worker...")

	// Run agent worker in background
	go func() {
		cmd := exec.Command("python3", "agent_daily_worker.py")
		output, err := cmd.CombinedOutput()
		
		if err != nil {
			log.Printf("❌ Agent daily worker failed: %v", err)
			log.Printf("   Output: %s", string(output))
		} else {
			log.Printf("✅ Agent daily worker completed")
		}
	}()

	c.JSON(http.StatusAccepted, gin.H{
		"status":  "processing",
		"message": "Agent worker started for all pending sessions.",
	})
}


