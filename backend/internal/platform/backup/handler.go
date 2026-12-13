// Package backup provides backup status tracking for the Somotracker
// backend, following ADR-0021 (Backup & Disaster Recovery).
package backup

import (
	"net/http"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"somotracker/internal/platform/apperr"
)

// Handler is the HTTP handler for backup status.
type Handler struct {
	svc Service
}

// NewHandler creates a backup handler.
func NewHandler(svc Service) *Handler {
	return &Handler{svc: svc}
}

// RegisterRoutes mounts the backup status routes on the given router.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	router.Get("/backup/status", h.BackupStatus)
	router.Get("/backup/status/:type", h.BackupStatusByType)
}

// BackupStatus returns the latest status for each backup type.
func (h *Handler) BackupStatus(c fiber.Ctx) error {
	all, err := h.svc.GetAllBackupStatus(c.Context())
	if err != nil {
		return apperr.New(apperr.INTERNAL_ERROR, "get backup status failed")
	}

	result := make(map[string]interface{})
	for _, bs := range all {
		result[bs.BackupType] = backupStatusResponse(bs)
	}

	return c.Status(http.StatusOK).JSON(result)
}

// BackupStatusByType returns the latest status for a specific backup type.
// If orgID is provided, returns status for that org's logical dumps.
func (h *Handler) BackupStatusByType(c fiber.Ctx) error {
	backupType := c.Params("type")

	var orgID *uuid.UUID
	if orgIDStr := c.Query("orgId"); orgIDStr != "" {
		parsed, err := uuid.Parse(orgIDStr)
		if err != nil {
			return apperr.New(apperr.INVALID_REQUEST, "invalid org ID")
		}
		orgID = &parsed
	}

	bs, err := h.svc.GetLatestBackupStatus(c.Context(), backupType, orgID)
	if err != nil {
		return apperr.New(apperr.INTERNAL_ERROR, "get backup status failed")
	}

	if bs == nil {
		return c.Status(http.StatusNotFound).JSON(map[string]interface{}{
			"backup_type": backupType,
			"status":      "never_run",
		})
	}

	return c.Status(http.StatusOK).JSON(backupStatusResponse(*bs))
}

func backupStatusResponse(bs BackupStatus) map[string]interface{} {
	result := map[string]interface{}{
		"backup_type": bs.BackupType,
		"status":      bs.Status,
		"started_at":  bs.StartedAt.Format(time.RFC3339),
		"created_at":  bs.CreatedAt.Format(time.RFC3339),
	}

	if bs.OrgID != nil {
		result["org_id"] = bs.OrgID.String()
	}
	if bs.CompletedAt != nil {
		result["completed_at"] = bs.CompletedAt.Format(time.RFC3339)
	}
	if bs.ErrorMessage != "" {
		result["error_message"] = bs.ErrorMessage
	}
	if bs.BackupPath != "" {
		result["backup_path"] = bs.BackupPath
	}
	if bs.SizeBytes > 0 {
		result["size_bytes"] = bs.SizeBytes
	}

	return result
}
