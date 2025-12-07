package services

import (
	"gymnastics-go-server/internal/models"
)

// DatabaseServiceInterface defines methods needed from database service
// Used by both ClassificationService and MetricsService
type DatabaseServiceInterface interface {
	SaveClassificationResults(sessionID string, classifications map[string]interface{}) error
	SaveMetricsResults(sessionID string, metricsResults []interface{}) error
	SaveCompleteAnalysis(sessionID string, classifications map[string]interface{}, metricsResults []interface{}) error
	UpsertSessionByFilename(session *models.Session) (string, error)
}















