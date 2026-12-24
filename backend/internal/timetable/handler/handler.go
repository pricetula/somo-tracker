package handler

import (
	"strconv"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	"somotracker/internal/platform/apperr"
	"somotracker/internal/platform/config"
	"somotracker/internal/platform/logger"
	"somotracker/internal/platform/rbac"
	"somotracker/internal/platform/validation"
	"somotracker/internal/timetable/service"
)

// Handler is the HTTP handler for the timetable domain.
type Handler struct {
	svc       *service.Service
	cfg       *config.Config
	log       *logger.Logger
	validator *validation.Validator
	rbacCfg   rbac.MiddlewareConfig
}

// New creates a timetable handler.
func New(svc *service.Service, cfg *config.Config, log *logger.Logger, rbacCfg rbac.MiddlewareConfig) *Handler {
	return &Handler{
		svc:       svc,
		cfg:       cfg,
		log:       log,
		validator: validation.New(),
		rbacCfg:   rbacCfg,
	}
}

// getActiveSchoolID returns the active school ID from the session context.
func getActiveSchoolID(c fiber.Ctx) (uuid.UUID, error) {
	schoolIDValue := c.Locals("activeSchoolID")
	if schoolIDValue == nil {
		return uuid.Nil, apperr.New(apperr.INVALID_REQUEST, "no active school in session")
	}
	schoolIDString, ok := schoolIDValue.(string)
	if !ok {
		return uuid.Nil, apperr.New(apperr.INVALID_REQUEST, "invalid active school ID")
	}
	schoolID, err := uuid.Parse(schoolIDString)
	if err != nil {
		return uuid.Nil, apperr.New(apperr.INVALID_REQUEST, "invalid active school ID")
	}
	return schoolID, nil
}

func (h *Handler) requireSchoolAccess(c fiber.Ctx, schoolID uuid.UUID) error {
	userIDValue := c.Locals("userID")
	if userIDValue == nil {
		return apperr.New(apperr.UNAUTHENTICATED, "user not authenticated")
	}
	userIDString, ok := userIDValue.(string)
	if !ok {
		return apperr.New(apperr.INVALID_REQUEST, "invalid user ID")
	}
	userID, err := uuid.Parse(userIDString)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid user ID")
	}
	// Note: In a real implementation, we'd check user's school access via RBAC
	// For now, the session resolver already ensures the user has access to the active school
	_ = userID
	return nil
}

// --- Periods ---

// ListPeriods returns all periods for the active school.
// @Summary      List periods
// @Description  Get all periods for the active school
// @Tags         timetable
// @Produce      json
// @Param        is_active query boolean false "Filter by active status"
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} service.PeriodListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/periods [get]
func (h *Handler) ListPeriods(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	var isActive *bool
	if isActiveStr := c.Query("is_active"); isActiveStr != "" {
		val := isActiveStr == "true"
		isActive = &val
	}

	resp, err := h.svc.ListPeriods(c.Context(), schoolID, isActive, page.Limit, page.Offset)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// CreatePeriod creates a new period for the active school.
// @Summary      Create period
// @Description  Create a new period for the active school
// @Tags         timetable
// @Accept       json
// @Produce      json
// @Param        request body service.CreatePeriodRequest true "Period"
// @Success      200 {object} service.PeriodResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/periods [post]
func (h *Handler) CreatePeriod(c fiber.Ctx) error {
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	var input service.CreatePeriodRequest
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	resp, err := h.svc.CreatePeriod(c.Context(), schoolID, input)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// UpdatePeriod updates a period by ID.
// @Summary      Update period
// @Description  Update a period by ID
// @Tags         timetable
// @Accept       json
// @Produce      json
// @Param        periodId path string true "Period ID"
// @Param        request body service.UpdatePeriodRequest true "Period"
// @Success      200 {object} service.PeriodResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/periods/{periodId} [patch]
func (h *Handler) UpdatePeriod(c fiber.Ctx) error {
	periodIDStr := c.Params("periodId")
	if periodIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "periodId is required")
	}
	periodID, err := uuid.Parse(periodIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid periodId")
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	var input service.UpdatePeriodRequest
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	resp, err := h.svc.UpdatePeriod(c.Context(), periodID, schoolID, input)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// DeletePeriod deletes a period by ID.
// @Summary      Delete period
// @Description  Delete a period by ID
// @Tags         timetable
// @Produce      json
// @Param        periodId path string true "Period ID"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/periods/{periodId} [delete]
func (h *Handler) DeletePeriod(c fiber.Ctx) error {
	periodIDStr := c.Params("periodId")
	if periodIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "periodId is required")
	}
	periodID, err := uuid.Parse(periodIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid periodId")
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	if err := h.svc.DeletePeriod(c.Context(), periodID, schoolID); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// --- Rooms ---

// ListRooms returns all rooms for the active school.
// @Summary      List rooms
// @Description  Get all rooms for the active school
// @Tags         timetable
// @Produce      json
// @Param        is_active query boolean false "Filter by active status"
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} service.RoomListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/rooms [get]
func (h *Handler) ListRooms(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	var isActive *bool
	if isActiveStr := c.Query("is_active"); isActiveStr != "" {
		val := isActiveStr == "true"
		isActive = &val
	}

	resp, err := h.svc.ListRooms(c.Context(), schoolID, isActive, page.Limit, page.Offset)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// CreateRoom creates a new room for the active school.
// @Summary      Create room
// @Description  Create a new room for the active school
// @Tags         timetable
// @Accept       json
// @Produce      json
// @Param        request body service.CreateRoomRequest true "Room"
// @Success      200 {object} service.RoomResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/rooms [post]
func (h *Handler) CreateRoom(c fiber.Ctx) error {
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	var input service.CreateRoomRequest
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	resp, err := h.svc.CreateRoom(c.Context(), schoolID, input)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// UpdateRoom updates a room by ID.
// @Summary      Update room
// @Description  Update a room by ID
// @Tags         timetable
// @Accept       json
// @Produce      json
// @Param        roomId path string true "Room ID"
// @Param        request body service.UpdateRoomRequest true "Room"
// @Success      200 {object} service.RoomResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/rooms/{roomId} [patch]
func (h *Handler) UpdateRoom(c fiber.Ctx) error {
	roomIDStr := c.Params("roomId")
	if roomIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "roomId is required")
	}
	roomID, err := uuid.Parse(roomIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid roomId")
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	var input service.UpdateRoomRequest
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	resp, err := h.svc.UpdateRoom(c.Context(), roomID, schoolID, input)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// DeleteRoom deletes a room by ID.
// @Summary      Delete room
// @Description  Delete a room by ID
// @Tags         timetable
// @Produce      json
// @Param        roomId path string true "Room ID"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/rooms/{roomId} [delete]
func (h *Handler) DeleteRoom(c fiber.Ctx) error {
	roomIDStr := c.Params("roomId")
	if roomIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "roomId is required")
	}
	roomID, err := uuid.Parse(roomIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid roomId")
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	if err := h.svc.DeleteRoom(c.Context(), roomID, schoolID); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// --- Timetable Entries ---

// ListTimetableEntries returns timetable entries with optional filters.
// @Summary      List timetable entries
// @Description  Get timetable entries for the active school with optional filters
// @Tags         timetable
// @Produce      json
// @Param        academic_term_id query string false "Filter by academic term"
// @Param        class_id query string false "Filter by class"
// @Param        teacher_id query string false "Filter by teacher"
// @Param        day_of_week query int false "Filter by day of week (1-7)"
// @Param        limit query int false "Page size"
// @Param        offset query int false "Page offset"
// @Success      200 {object} service.TimetableEntryListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/entries [get]
func (h *Handler) ListTimetableEntries(c fiber.Ctx) error {
	page, err := h.validator.Pagination(c, h.cfg.DefaultPageSize, h.cfg.MaxPageSize)
	if err != nil {
		return err
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	var academicTermID, classID, teacherID uuid.NullUUID
	if s := c.Query("academic_term_id"); s != "" {
		if id, err := uuid.Parse(s); err == nil {
			academicTermID = uuid.NullUUID{UUID: id, Valid: true}
		}
	}
	if s := c.Query("class_id"); s != "" {
		if id, err := uuid.Parse(s); err == nil {
			classID = uuid.NullUUID{UUID: id, Valid: true}
		}
	}
	if s := c.Query("teacher_id"); s != "" {
		if id, err := uuid.Parse(s); err == nil {
			teacherID = uuid.NullUUID{UUID: id, Valid: true}
		}
	}

	var dayOfWeek *int32
	if s := c.Query("day_of_week"); s != "" {
		if d, err := strconv.Atoi(s); err == nil && d >= 1 && d <= 7 {
			val := int32(d)
			dayOfWeek = &val
		}
	}

	resp, err := h.svc.ListTimetableEntries(c.Context(), schoolID, academicTermID, classID, teacherID, dayOfWeek, page.Limit, page.Offset)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// CreateTimetableEntry creates a new timetable entry.
// @Summary      Create timetable entry
// @Description  Create a new timetable entry for the active school
// @Tags         timetable
// @Accept       json
// @Produce      json
// @Param        request body service.CreateTimetableEntryRequest true "Timetable Entry"
// @Success      200 {object} service.TimetableEntryResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      409 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/entries [post]
func (h *Handler) CreateTimetableEntry(c fiber.Ctx) error {
	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	var input service.CreateTimetableEntryRequest
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	resp, err := h.svc.CreateTimetableEntry(c.Context(), schoolID, input)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// GetTimetableEntry returns a single timetable entry by ID.
// @Summary      Get timetable entry
// @Description  Get a timetable entry by ID
// @Tags         timetable
// @Produce      json
// @Param        entryId path string true "Entry ID"
// @Success      200 {object} service.TimetableEntryResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/entries/{entryId} [get]
func (h *Handler) GetTimetableEntry(c fiber.Ctx) error {
	entryIDStr := c.Params("entryId")
	if entryIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "entryId is required")
	}
	entryID, err := uuid.Parse(entryIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid entryId")
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	resp, err := h.svc.GetTimetableEntry(c.Context(), entryID, schoolID)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// UpdateTimetableEntry updates a timetable entry by ID.
// @Summary      Update timetable entry
// @Description  Update a timetable entry by ID
// @Tags         timetable
// @Accept       json
// @Produce      json
// @Param        entryId path string true "Entry ID"
// @Param        request body service.UpdateTimetableEntryRequest true "Timetable Entry"
// @Success      200 {object} service.TimetableEntryResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Failure      409 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/entries/{entryId} [patch]
func (h *Handler) UpdateTimetableEntry(c fiber.Ctx) error {
	entryIDStr := c.Params("entryId")
	if entryIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "entryId is required")
	}
	entryID, err := uuid.Parse(entryIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid entryId")
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	var input service.UpdateTimetableEntryRequest
	if err := h.validator.BindAndValidate(c, &input); err != nil {
		return err
	}

	resp, err := h.svc.UpdateTimetableEntry(c.Context(), entryID, schoolID, input)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// DeleteTimetableEntry deletes a timetable entry by ID.
// @Summary      Delete timetable entry
// @Description  Delete a timetable entry by ID
// @Tags         timetable
// @Produce      json
// @Param        entryId path string true "Entry ID"
// @Success      200 {object} map[string]interface{}
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      403 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/entries/{entryId} [delete]
func (h *Handler) DeleteTimetableEntry(c fiber.Ctx) error {
	entryIDStr := c.Params("entryId")
	if entryIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "entryId is required")
	}
	entryID, err := uuid.Parse(entryIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid entryId")
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	if err := h.svc.DeleteTimetableEntry(c.Context(), entryID, schoolID); err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(fiber.Map{"ok": true})
}

// GetClassWeeklyTimetable returns the weekly timetable for a class.
// @Summary      Get class weekly timetable
// @Description  Get all timetable entries for a class organized by day and period
// @Tags         timetable
// @Produce      json
// @Param        classId path string true "Class ID"
// @Param        termId query string true "Academic Term ID"
// @Success      200 {object} service.TimetableEntryListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/classes/{classId}/weekly [get]
func (h *Handler) GetClassWeeklyTimetable(c fiber.Ctx) error {
	classIDStr := c.Params("classId")
	if classIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "classId is required")
	}
	classID, err := uuid.Parse(classIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid classId")
	}

	termIDStr := c.Query("termId")
	if termIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "termId is required")
	}
	termID, err := uuid.Parse(termIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid termId")
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	resp, err := h.svc.GetClassWeeklyTimetable(c.Context(), classID, termID)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// GetTeacherWeeklyTimetable returns the weekly timetable for a teacher.
// @Summary      Get teacher weekly timetable
// @Description  Get all timetable entries for a teacher organized by day and period
// @Tags         timetable
// @Produce      json
// @Param        teacherId path string true "Teacher ID"
// @Param        termId query string true "Academic Term ID"
// @Success      200 {object} service.TimetableEntryListResponse
// @Failure      400 {object} apperr.ErrorResponse
// @Failure      404 {object} apperr.ErrorResponse
// @Router       /api/v1/timetable/teachers/{teacherId}/weekly [get]
func (h *Handler) GetTeacherWeeklyTimetable(c fiber.Ctx) error {
	teacherIDStr := c.Params("teacherId")
	if teacherIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "teacherId is required")
	}
	teacherID, err := uuid.Parse(teacherIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid teacherId")
	}

	termIDStr := c.Query("termId")
	if termIDStr == "" {
		return apperr.New(apperr.INVALID_REQUEST, "termId is required")
	}
	termID, err := uuid.Parse(termIDStr)
	if err != nil {
		return apperr.New(apperr.INVALID_REQUEST, "invalid termId")
	}

	schoolID, err := getActiveSchoolID(c)
	if err != nil {
		return err
	}
	if err := h.requireSchoolAccess(c, schoolID); err != nil {
		return err
	}

	resp, err := h.svc.GetTeacherWeeklyTimetable(c.Context(), teacherID, termID)
	if err != nil {
		return err
	}
	return c.Status(http.StatusOK).JSON(resp)
}

// RegisterRoutes registers timetable routes under /api/v1.
func (h *Handler) RegisterRoutes(router fiber.Router) {
	timetable := router.Group("/timetable")

	// Periods
	periods := timetable.Group("/periods")
	periods.Get("/", rbac.RequireGuardian(h.rbacCfg), h.ListPeriods)
	periods.Post("/", rbac.RequireAdmin(h.rbacCfg), h.CreatePeriod)
	periods.Patch("/:periodId", rbac.RequireAdmin(h.rbacCfg), h.UpdatePeriod)
	periods.Delete("/:periodId", rbac.RequireAdmin(h.rbacCfg), h.DeletePeriod)

	// Rooms
	rooms := timetable.Group("/rooms")
	rooms.Get("/", rbac.RequireGuardian(h.rbacCfg), h.ListRooms)
	rooms.Post("/", rbac.RequireAdmin(h.rbacCfg), h.CreateRoom)
	rooms.Patch("/:roomId", rbac.RequireAdmin(h.rbacCfg), h.UpdateRoom)
	rooms.Delete("/:roomId", rbac.RequireAdmin(h.rbacCfg), h.DeleteRoom)

	// Timetable Entries
	entries := timetable.Group("/entries")
	entries.Get("/", rbac.RequireGuardian(h.rbacCfg), h.ListTimetableEntries)
	entries.Post("/", rbac.RequireAdmin(h.rbacCfg), h.CreateTimetableEntry)
	entries.Get("/:entryId", rbac.RequireGuardian(h.rbacCfg), h.GetTimetableEntry)
	entries.Patch("/:entryId", rbac.RequireAdmin(h.rbacCfg), h.UpdateTimetableEntry)
	entries.Delete("/:entryId", rbac.RequireAdmin(h.rbacCfg), h.DeleteTimetableEntry)

	// Weekly views
	timetable.Get("/classes/:classId/weekly", rbac.RequireGuardian(h.rbacCfg), h.GetClassWeeklyTimetable)
	timetable.Get("/teachers/:teacherId/weekly", rbac.RequireGuardian(h.rbacCfg), h.GetTeacherWeeklyTimetable)
}
