package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuthUser struct {
	UserID            uuid.UUID  `json:"user_id"`
	EmployeeID        *uuid.UUID `json:"employee_id,omitempty"`
	EmployeeNo        string     `json:"employee_no,omitempty"`
	FullName          string     `json:"full_name,omitempty"`
	Username          string     `json:"username"`
	PasswordHash      string     `json:"-"`
	Role              string     `json:"role"`
	BoundDeviceID     string     `json:"bound_device_id,omitempty"`
	BoundDeviceName   string     `json:"bound_device_name,omitempty"`
	IsActive          bool       `json:"is_active"`
	PayGroupID        *uuid.UUID `json:"pay_group_id,omitempty"`
	DefaultLocationID *uuid.UUID `json:"default_location_id,omitempty"`
}

type AuthRepository struct {
	db *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) FindByUsername(ctx context.Context, username string) (*AuthUser, error) {
	const q = `
		SELECT u.id, e.id, COALESCE(e.employee_no, ''), COALESCE(e.full_name, u.username),
		       u.username, u.password_hash, u.role, COALESCE(u.bound_device_id, ''),
		       COALESCE(u.bound_device_name, ''), u.is_active, e.pay_group_id, e.default_location_id
		FROM users u
		LEFT JOIN employees e ON e.user_id = u.id
		WHERE u.username = $1
		LIMIT 1
	`
	var u AuthUser
	err := r.db.QueryRow(ctx, q, username).Scan(
		&u.UserID, &u.EmployeeID, &u.EmployeeNo, &u.FullName,
		&u.Username, &u.PasswordHash, &u.Role, &u.BoundDeviceID,
		&u.BoundDeviceName, &u.IsActive, &u.PayGroupID, &u.DefaultLocationID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find user by username: %w", err)
	}
	return &u, nil
}

func (r *AuthRepository) FindByUserID(ctx context.Context, userID uuid.UUID) (*AuthUser, error) {
	const q = `
		SELECT u.id, e.id, COALESCE(e.employee_no, ''), COALESCE(e.full_name, u.username),
		       u.username, u.password_hash, u.role, COALESCE(u.bound_device_id, ''),
		       COALESCE(u.bound_device_name, ''), u.is_active, e.pay_group_id, e.default_location_id
		FROM users u
		LEFT JOIN employees e ON e.user_id = u.id
		WHERE u.id = $1
		LIMIT 1
	`
	var u AuthUser
	err := r.db.QueryRow(ctx, q, userID).Scan(
		&u.UserID, &u.EmployeeID, &u.EmployeeNo, &u.FullName,
		&u.Username, &u.PasswordHash, &u.Role, &u.BoundDeviceID,
		&u.BoundDeviceName, &u.IsActive, &u.PayGroupID, &u.DefaultLocationID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("find user by id: %w", err)
	}
	return &u, nil
}

func (r *AuthRepository) BindDeviceAndTouchLogin(ctx context.Context, userID uuid.UUID, deviceID, deviceName string) error {
	const q = `
		UPDATE users
		SET bound_device_id = CASE WHEN COALESCE(bound_device_id, '') = '' AND $2 <> '' THEN $2 ELSE bound_device_id END,
		    bound_device_name = CASE WHEN COALESCE(bound_device_id, '') = '' AND $2 <> '' THEN $3 ELSE bound_device_name END,
		    device_bound_at = CASE WHEN COALESCE(bound_device_id, '') = '' AND $2 <> '' THEN NOW() ELSE device_bound_at END,
		    last_login_at = NOW(),
		    updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(ctx, q, userID, deviceID, deviceName)
	return err
}

func (r *AuthRepository) UpdatePassword(ctx context.Context, userID uuid.UUID, newHash string) error {
	_, err := r.db.Exec(ctx, `UPDATE users SET password_hash = $2, updated_at = NOW() WHERE id = $1`, userID, newHash)
	return err
}

func (r *AuthRepository) ResetEmployeeDevice(ctx context.Context, employeeID, actorUserID uuid.UUID) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var userID uuid.UUID
	var oldDevice string
	err = tx.QueryRow(ctx, `
		SELECT u.id, COALESCE(u.bound_device_id, '')
		FROM employees e
		JOIN users u ON u.id = e.user_id
		WHERE e.id = $1
	`, employeeID).Scan(&userID, &oldDevice)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE users
		SET bound_device_id = NULL, bound_device_name = NULL, device_bound_at = NULL, updated_at = NOW()
		WHERE id = $1
	`, userID); err != nil {
		return err
	}

	oldVal, _ := json.Marshal(map[string]any{"bound_device_id": oldDevice})
	newVal, _ := json.Marshal(map[string]any{"bound_device_id": nil, "reset_at": time.Now().UTC()})
	if _, err := tx.Exec(ctx, `
		INSERT INTO audit_logs (actor_user_id, action, entity_type, entity_id, old_values, new_values)
		VALUES ($1, 'RESET_DEVICE_BINDING', 'employees', $2, $3::jsonb, $4::jsonb)
	`, actorUserID, employeeID, string(oldVal), string(newVal)); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
