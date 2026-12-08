package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/factory-payroll/backend/internal/auth"
	"github.com/factory-payroll/backend/internal/domain"
	"github.com/factory-payroll/backend/internal/repository"
	"github.com/factory-payroll/backend/internal/service"
	"github.com/factory-payroll/backend/internal/storage"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Handlers groups HTTP route handlers for health, auth, mobile, and admin APIs.
type Handlers struct {
	db             *pgxpool.Pool
	tokens         *auth.TokenManager
	storage        storage.ObjectStorage
	tz             *time.Location
	authRepo       *repository.AuthRepository
	masterRepo     *repository.MasterRepository
	workflowRepo   *repository.WorkflowRepository
	attendanceRepo *repository.AttendanceRepository
	payrollRepo    *repository.PayrollRepository
	payrollRunner  *service.PayrollRunner
}

func NewHandlers(
	db *pgxpool.Pool,
	tokens *auth.TokenManager,
	store storage.ObjectStorage,
	tz *time.Location,
	authRepo *repository.AuthRepository,
	masterRepo *repository.MasterRepository,
	workflowRepo *repository.WorkflowRepository,
	attendanceRepo *repository.AttendanceRepository,
	payrollRepo *repository.PayrollRepository,
	payrollRunner *service.PayrollRunner,
) *Handlers {
	return &Handlers{
		db:             db,
		tokens:         tokens,
		storage:        store,
		tz:             tz,
		authRepo:       authRepo,
		masterRepo:     masterRepo,
		workflowRepo:   workflowRepo,
		attendanceRepo: attendanceRepo,
		payrollRepo:    payrollRepo,
		payrollRunner:  payrollRunner,
	}
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		WriteErr(w, http.StatusBadRequest, "INVALID_JSON", "Payload JSON tidak valid")
		return false
	}
	return true
}

func parseUUIDParam(w http.ResponseWriter, r *http.Request, param string) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, param))
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "INVALID_ID", param+" tidak valid")
		return uuid.Nil, false
	}
	return id, true
}

func writeRepoErr(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		WriteErr(w, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, repository.ErrConflict):
		WriteErr(w, http.StatusConflict, "CONFLICT", err.Error())
	case errors.Is(err, repository.ErrPayrollLocked):
		WriteErr(w, http.StatusConflict, "PAYROLL_LOCKED", err.Error())
	case errors.Is(err, repository.ErrInsufficientQuota):
		WriteErr(w, http.StatusUnprocessableEntity, "INSUFFICIENT_LEAVE_QUOTA", "Kuota cuti tidak mencukupi")
	default:
		WriteErr(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
}

func (h *Handlers) Health(w http.ResponseWriter, r *http.Request) {
	if h.db != nil {
		if err := h.db.Ping(r.Context()); err != nil {
			WriteErr(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", err.Error())
			return
		}
	}
	WriteOK(w, "OK", map[string]any{
		"service": "factory-payroll-api",
		"status":  "healthy",
	})
}

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username   string `json:"username"`
		Password   string `json:"password"`
		DeviceName string `json:"device_name"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	user, err := h.authRepo.FindByUsername(r.Context(), strings.TrimSpace(req.Username))
	if errors.Is(err, repository.ErrNotFound) || (err == nil && !auth.CheckPassword(user.PasswordHash, req.Password)) {
		WriteErr(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Username atau password salah")
		return
	}
	if err != nil {
		WriteErr(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	if !user.IsActive {
		WriteErr(w, http.StatusForbidden, "USER_INACTIVE", "Akun tidak aktif")
		return
	}

	deviceID := strings.TrimSpace(r.Header.Get("X-Device-ID"))
	if user.Role == "EMPLOYEE" && deviceID != "" && user.BoundDeviceID != "" && user.BoundDeviceID != deviceID {
		WriteErr(w, http.StatusForbidden, "DEVICE_MISMATCH", "Akun ini terdaftar pada perangkat lain. Hubungi HR untuk reset perangkat.")
		return
	}
	if err := h.authRepo.BindDeviceAndTouchLogin(r.Context(), user.UserID, deviceID, req.DeviceName); err != nil {
		WriteErr(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	boundID := user.BoundDeviceID
	if boundID == "" {
		boundID = deviceID
	}

	access, refresh, err := h.tokens.IssuePair(user.UserID, user.EmployeeID, user.Username, user.Role, boundID)
	if err != nil {
		WriteErr(w, http.StatusInternalServerError, "TOKEN_ERROR", err.Error())
		return
	}
	WriteOK(w, "Login berhasil", map[string]any{
		"access_token":  access,
		"refresh_token": refresh,
		"user":          user,
	})
}

func (h *Handlers) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	claims, err := h.tokens.Parse(req.RefreshToken, "refresh")
	if err != nil {
		WriteErr(w, http.StatusUnauthorized, "UNAUTHORIZED", "Refresh token tidak valid atau kedaluwarsa")
		return
	}
	user, err := h.authRepo.FindByUserID(r.Context(), claims.UserID)
	if err != nil || !user.IsActive {
		WriteErr(w, http.StatusUnauthorized, "UNAUTHORIZED", "User tidak ditemukan atau nonaktif")
		return
	}
	access, refresh, err := h.tokens.IssuePair(user.UserID, user.EmployeeID, user.Username, user.Role, user.BoundDeviceID)
	if err != nil {
		WriteErr(w, http.StatusInternalServerError, "TOKEN_ERROR", err.Error())
		return
	}
	WriteOK(w, "Token diperbarui", map[string]any{
		"access_token":  access,
		"refresh_token": refresh,
	})
}

func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	WriteOK(w, "Logout berhasil", nil)
}

func (h *Handlers) Me(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	user, err := h.authRepo.FindByUserID(r.Context(), claims.UserID)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "OK", user)
}

func (h *Handlers) UpdatePassword(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if len(req.NewPassword) < 8 {
		WriteErr(w, http.StatusBadRequest, "WEAK_PASSWORD", "Password baru minimal 8 karakter")
		return
	}
	user, err := h.authRepo.FindByUserID(r.Context(), claims.UserID)
	if err != nil {
		writeRepoErr(w, err)
		return
	}
	if !auth.CheckPassword(user.PasswordHash, req.OldPassword) {
		WriteErr(w, http.StatusBadRequest, "INVALID_PASSWORD", "Password lama tidak sesuai")
		return
	}
	hash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		WriteErr(w, http.StatusInternalServerError, "HASH_ERROR", err.Error())
		return
	}
	if err := h.authRepo.UpdatePassword(r.Context(), claims.UserID, hash); err != nil {
		WriteErr(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	WriteOK(w, "Password berhasil diperbarui", nil)
}

func (h *Handlers) ResetEmployeeDevice(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	empID, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	if err := h.authRepo.ResetEmployeeDevice(r.Context(), empID, claims.UserID); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Device binding berhasil direset", nil)
}

func (h *Handlers) MobileClockIn(w http.ResponseWriter, r *http.Request) {
	h.handleClock(w, r, domain.LogClockIn)
}

func (h *Handlers) MobileClockOut(w http.ResponseWriter, r *http.Request) {
	h.handleClock(w, r, domain.LogClockOut)
}

func (h *Handlers) handleClock(w http.ResponseWriter, r *http.Request, logType domain.LogType) {
	claims, _ := ClaimsFromContext(r.Context())
	if claims.EmployeeID == nil {
		WriteErr(w, http.StatusForbidden, "NO_EMPLOYEE_PROFILE", "Akun tidak terhubung ke data karyawan")
		return
	}
	if err := r.ParseMultipartForm(storage.MaxSelfieSizeBytes + (1 << 20)); err != nil {
		WriteErr(w, http.StatusBadRequest, "INVALID_MULTIPART", "Gagal membaca form multipart selfie & GPS")
		return
	}

	lat, err1 := strconv.ParseFloat(r.FormValue("latitude"), 64)
	lng, err2 := strconv.ParseFloat(r.FormValue("longitude"), 64)
	if err1 != nil || err2 != nil {
		WriteErr(w, http.StatusBadRequest, "INVALID_COORDINATES", "latitude dan longitude wajib valid")
		return
	}
	acc, _ := strconv.ParseFloat(r.FormValue("gps_accuracy_meters"), 64)
	isMock := r.FormValue("is_mock_location") == "true"
	isOffline := r.FormValue("is_offline_synced") == "true"
	deviceID := strings.TrimSpace(r.Header.Get("X-Device-ID"))

	capturedAt := time.Now().In(h.tz)
	if rawTS := strings.TrimSpace(r.FormValue("captured_at")); rawTS != "" {
		if parsed, err := time.Parse(time.RFC3339, rawTS); err == nil {
			capturedAt = parsed
		}
	}

	sched, err := h.attendanceRepo.ResolveActiveSchedule(r.Context(), *claims.EmployeeID, capturedAt, h.tz)
	if errors.Is(err, repository.ErrNoActiveShift) {
		WriteErr(w, http.StatusUnprocessableEntity, "NO_ACTIVE_SHIFT", "Tidak ada jadwal shift aktif pada jendela waktu saat ini")
		return
	}
	if err != nil {
		WriteErr(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	file, _, err := r.FormFile("selfie")
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "MISSING_SELFIE", "Foto selfie wajib dilampirkan")
		return
	}
	defer file.Close()

	selfieURL, err := h.storage.SaveImage(r.Context(), "selfies", file)
	if err != nil {
		WriteErr(w, http.StatusBadRequest, "INVALID_SELFIE", err.Error())
		return
	}

	eval := service.EvaluateAttendance(sched.Location, service.ClockEventInput{
		Latitude:          lat,
		Longitude:         lng,
		GPSAccuracyMeters: acc,
		IsMockLocation:    isMock,
		DeviceID:          deviceID,
		BoundDeviceID:     claims.DeviceID,
	})

	logID, err := h.attendanceRepo.RecordClockEvent(r.Context(), repository.ClockRecordInput{
		EmployeeID:        *claims.EmployeeID,
		LocationID:        sched.Location.ID,
		ScheduleID:        sched.ScheduleID,
		WorkDate:          sched.WorkDate,
		Shift:             sched.Shift,
		LogType:           logType,
		CapturedAt:        capturedAt,
		Latitude:          lat,
		Longitude:         lng,
		GPSAccuracyMeters: acc,
		IsMockLocation:    isMock,
		SelfieURL:         selfieURL,
		DeviceID:          deviceID,
		IsOfflineSynced:   isOffline,
		Evaluation:        eval,
		Timezone:          h.tz,
	})
	if errors.Is(err, repository.ErrPayrollLocked) {
		WriteErr(w, http.StatusConflict, "PAYROLL_LOCKED", "Tanggal absensi sudah dikunci untuk payroll")
		return
	}
	if errors.Is(err, repository.ErrDuplicateClock) {
		WriteErr(w, http.StatusConflict, "DUPLICATE_CLOCK_EVENT", "Sudah melakukan absensi pada shift ini")
		return
	}
	if err != nil {
		WriteErr(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}

	msg := "Absensi berhasil dicatat"
	if eval.VerificationStatus == domain.VerificationFlagged {
		msg = "Absensi tercatat dengan status FLAGGED untuk review atasan"
	}
	WriteOK(w, msg, map[string]any{
		"log_id":              logID,
		"work_date":           sched.WorkDate.Format("2006-01-02"),
		"shift_code":          sched.Shift.Code,
		"shift_name":          sched.Shift.Name,
		"captured_at":         capturedAt,
		"distance_meters":     eval.DistanceMeters,
		"is_within_geofence":  eval.IsWithinGeofence,
		"verification_status": eval.VerificationStatus,
		"flag_reasons":        eval.FlagReasons,
		"selfie_url":          selfieURL,
	})
}

func (h *Handlers) AdminListAttendanceLogs(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	logs, err := h.attendanceRepo.ListLogsByStatus(r.Context(), status, limit)
	if err != nil {
		WriteErr(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	WriteOK(w, "OK", logs)
}

func (h *Handlers) AdminReviewAttendanceLog(w http.ResponseWriter, r *http.Request) {
	claims, _ := ClaimsFromContext(r.Context())
	logID, ok := parseUUIDParam(w, r, "id")
	if !ok {
		return
	}
	var req struct {
		Decision    string `json:"decision"`
		ReviewNotes string `json:"review_notes"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := h.attendanceRepo.ReviewFlaggedLog(r.Context(), logID, claims.UserID, req.Decision, req.ReviewNotes); err != nil {
		writeRepoErr(w, err)
		return
	}
	WriteOK(w, "Review log absensi berhasil disimpan", nil)
}
