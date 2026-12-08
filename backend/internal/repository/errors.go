package repository

import "errors"

var (
	ErrNotFound          = errors.New("record not found")
	ErrConflict          = errors.New("resource conflict")
	ErrDeviceMismatch    = errors.New("device mismatch")
	ErrPayrollLocked     = errors.New("attendance or period is locked for payroll")
	ErrNoActiveShift     = errors.New("no active shift schedule found for current time window")
	ErrDuplicateClock    = errors.New("duplicate clock event for this work date")
	ErrInsufficientQuota = errors.New("insufficient leave quota")
)
