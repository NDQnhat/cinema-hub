package auth

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"cinema-hub-backend-go/internal/database"
	"cinema-hub-backend-go/internal/domain"

	"github.com/go-sql-driver/mysql"
)

type queryExecer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Role mirrors the roles table row.
type Role struct {
	ID          int32
	Name        string
	Slug        string
	Description *string
}

// User mirrors the users table row plus roles ordered by roles.id ASC.
type User struct {
	ID              int64
	Email           string
	Phone           *string
	PasswordHash    string
	FullName        string
	AvatarURL       *string
	DateOfBirth     *time.Time
	Gender          *domain.Gender
	IsActive        bool
	EmailVerifiedAt *time.Time
	AuthProvider    *string
	ProviderID      *string
	LastLoginAt     *time.Time
	CreatedAt       *time.Time
	UpdatedAt       *time.Time
	Roles           []Role
}

// RefreshToken mirrors the refresh_tokens table row.
type RefreshToken struct {
	ID         int64
	UserID     int64
	Token      string
	ExpiryDate time.Time
	IsRevoked  bool
	CreatedAt  *time.Time
}

// EmailOTP mirrors the email_otps table row.
type EmailOTP struct {
	ID                  int64
	Email               string
	Purpose             domain.OtpPurpose
	OTPHash             *string
	ExpiresAt           *time.Time
	ResetTokenHash      *string
	ResetTokenExpiresAt *time.Time
	FailedAttempts      int
	BlockedUntil        *time.Time
	SendCountWindow     int
	WindowStartAt       *time.Time
	LastSentAt          *time.Time
	UsedAt              *time.Time
	CreatedAt           *time.Time
	UpdatedAt           *time.Time
}

// UserRepository defines persistence operations for users and roles.
// Exported for reuse in later waves (e.g., Wave 3A/5B UserServiceImpl).
type UserRepository interface {
	ExistsByEmail(ctx context.Context, email string) (bool, error)
	ExistsByPhone(ctx context.Context, phone string) (bool, error)
	ExistsByPhoneAndIDNot(ctx context.Context, phone string, excludeUserID int64) (bool, error)
	FindByEmailWithRoles(ctx context.Context, email string) (*User, error)
	FindByIDWithRoles(ctx context.Context, id int64) (*User, error)
	FindRoleBySlug(ctx context.Context, slug string) (*Role, error)
	CreateUserWithRole(ctx context.Context, u *User, roleID int32) (int64, error)
	UpdateLastLogin(ctx context.Context, userID int64, lastLoginAt, updatedAt time.Time) error
	UpdateGoogleLink(ctx context.Context, u *User) error
	UpdateProfile(ctx context.Context, userID int64, fullName string, phone *string, updatedAt time.Time) error
	UpdatePassword(ctx context.Context, userID int64, passwordHash string, emailVerifiedAt *time.Time, updatedAt time.Time) error
}

// RefreshTokenRepository defines persistence operations for refresh tokens.
// RevokeAllByUserID is exported for reuse in later waves (e.g., UserServiceImpl).
type RefreshTokenRepository interface {
	Create(ctx context.Context, rt *RefreshToken) (int64, error)
	FindWithLockByToken(ctx context.Context, token string) (*RefreshToken, error)
	RevokeByID(ctx context.Context, id int64) error
	RevokeByToken(ctx context.Context, token string) error
	RevokeAllByUserID(ctx context.Context, userID int64) (int64, error)
	DeleteExpiredOrOldRevoked(ctx context.Context, now, revokedCutoff time.Time) (int64, error)
}

// EmailOTPRepository defines persistence operations for email_otps.
type EmailOTPRepository interface {
	FindWithLockByEmailAndPurpose(ctx context.Context, email string, purpose domain.OtpPurpose) (*EmailOTP, error)
	InsertInitial(ctx context.Context, email string, purpose domain.OtpPurpose, now time.Time) (int64, error)
	Update(ctx context.Context, otp *EmailOTP) error
	PurgeStale(ctx context.Context, cutoff time.Time) (int64, error)
}

// NotificationCreator inserts best-effort notifications without aborting auth flows.
type NotificationCreator interface {
	CreateNotificationSafe(ctx context.Context, userID int64, title, message string, notifType domain.NotificationType, metadata map[string]any)
}

func txOrDB(ctx context.Context, db *sql.DB) queryExecer {
	if tx, ok := database.TxFromContext(ctx); ok {
		return tx
	}
	return db
}

// SQLUserRepository implements UserRepository backed by MySQL via database/sql.
type SQLUserRepository struct {
	db *sql.DB
}

// NewSQLUserRepository creates a SQLUserRepository.
func NewSQLUserRepository(db *sql.DB) *SQLUserRepository {
	return &SQLUserRepository{db: db}
}

func (r *SQLUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	if err := txOrDB(ctx, r.db).QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)`, email).Scan(&exists); err != nil {
		return false, fmt.Errorf("exists user by email: %w", err)
	}
	return exists, nil
}

func (r *SQLUserRepository) ExistsByPhone(ctx context.Context, phone string) (bool, error) {
	var exists bool
	if err := txOrDB(ctx, r.db).QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE phone = ?)`, phone).Scan(&exists); err != nil {
		return false, fmt.Errorf("exists user by phone: %w", err)
	}
	return exists, nil
}

func (r *SQLUserRepository) ExistsByPhoneAndIDNot(ctx context.Context, phone string, excludeUserID int64) (bool, error) {
	var exists bool
	if err := txOrDB(ctx, r.db).QueryRowContext(
		ctx,
		`SELECT EXISTS(SELECT 1 FROM users WHERE phone = ? AND id <> ?)`,
		phone, excludeUserID,
	).Scan(&exists); err != nil {
		return false, fmt.Errorf("exists user by phone excluding id: %w", err)
	}
	return exists, nil
}

const selectUserWithRolesSQL = `
SELECT u.id, u.email, u.phone, u.password_hash, u.full_name, u.avatar_url,
       u.date_of_birth, u.gender, COALESCE(u.is_active = b'1', 0),
       u.email_verified_at, u.auth_provider, u.provider_id,
       u.last_login_at, u.created_at, u.updated_at,
       r.id, r.name, r.slug
FROM users u
LEFT JOIN user_roles ur ON ur.user_id = u.id
LEFT JOIN roles r ON r.id = ur.role_id
WHERE %s
ORDER BY r.id ASC`

func (r *SQLUserRepository) FindByEmailWithRoles(ctx context.Context, email string) (*User, error) {
	return r.findUserWithRoles(ctx, "u.email = ?", email)
}

func (r *SQLUserRepository) FindByIDWithRoles(ctx context.Context, id int64) (*User, error) {
	return r.findUserWithRoles(ctx, "u.id = ?", id)
}

func (r *SQLUserRepository) findUserWithRoles(ctx context.Context, whereClause string, arg any) (*User, error) {
	query := fmt.Sprintf(selectUserWithRolesSQL, whereClause)
	rows, err := txOrDB(ctx, r.db).QueryContext(ctx, query, arg)
	if err != nil {
		return nil, fmt.Errorf("find user with roles: %w", err)
	}
	defer rows.Close()

	var user *User
	seenRoles := make(map[int32]struct{})

	for rows.Next() {
		var (
			id              int64
			email           string
			phone           sql.NullString
			passwordHash    string
			fullName        string
			avatarURL       sql.NullString
			dateOfBirth     sql.NullTime
			genderNS        sql.NullString
			isActive        bool
			emailVerifiedAt sql.NullTime
			authProvider    sql.NullString
			providerID      sql.NullString
			lastLoginAt     sql.NullTime
			createdAt       sql.NullTime
			updatedAt       sql.NullTime
			roleID          sql.NullInt32
			roleName        sql.NullString
			roleSlug        sql.NullString
		)
		if err := rows.Scan(
			&id, &email, &phone, &passwordHash, &fullName, &avatarURL,
			&dateOfBirth, &genderNS, &isActive,
			&emailVerifiedAt, &authProvider, &providerID,
			&lastLoginAt, &createdAt, &updatedAt,
			&roleID, &roleName, &roleSlug,
		); err != nil {
			return nil, fmt.Errorf("scan user with roles: %w", err)
		}

		if user == nil {
			gender, err := domain.GenderFromNullString(genderNS)
			if err != nil {
				return nil, fmt.Errorf("parse user %d gender: %w", id, err)
			}
			user = &User{
				ID:              id,
				Email:           email,
				Phone:           nullableStrPtr(phone),
				PasswordHash:    passwordHash,
				FullName:        fullName,
				AvatarURL:       nullableStrPtr(avatarURL),
				DateOfBirth:     nullableTimePtr(dateOfBirth),
				Gender:          gender,
				IsActive:        isActive,
				EmailVerifiedAt: nullableTimePtr(emailVerifiedAt),
				AuthProvider:    nullableStrPtr(authProvider),
				ProviderID:      nullableStrPtr(providerID),
				LastLoginAt:     nullableTimePtr(lastLoginAt),
				CreatedAt:       nullableTimePtr(createdAt),
				UpdatedAt:       nullableTimePtr(updatedAt),
			}
		}

		if roleID.Valid {
			if _, exists := seenRoles[roleID.Int32]; !exists {
				seenRoles[roleID.Int32] = struct{}{}
				user.Roles = append(user.Roles, Role{
					ID:   roleID.Int32,
					Name: roleName.String,
					Slug: roleSlug.String,
				})
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate user with roles: %w", err)
	}
	return user, nil
}

func (r *SQLUserRepository) FindRoleBySlug(ctx context.Context, slug string) (*Role, error) {
	var (
		role Role
		desc sql.NullString
	)
	err := txOrDB(ctx, r.db).QueryRowContext(
		ctx,
		`SELECT id, name, slug, description FROM roles WHERE slug = ?`,
		slug,
	).Scan(&role.ID, &role.Name, &role.Slug, &desc)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find role by slug %q: %w", slug, err)
	}
	role.Description = nullableStrPtr(desc)
	return &role, nil
}

func (r *SQLUserRepository) CreateUserWithRole(ctx context.Context, u *User, roleID int32) (int64, error) {
	exec := txOrDB(ctx, r.db)
	res, err := exec.ExecContext(
		ctx,
		`INSERT INTO users (email, phone, password_hash, full_name, avatar_url, is_active,
		                    email_verified_at, auth_provider, provider_id, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, b'1', ?, ?, ?, ?, ?)`,
		u.Email,
		sqlNullString(u.Phone),
		u.PasswordHash,
		u.FullName,
		sqlNullString(u.AvatarURL),
		sqlNullTime(u.EmailVerifiedAt),
		sqlNullString(u.AuthProvider),
		sqlNullString(u.ProviderID),
		sqlNullTime(u.CreatedAt),
		sqlNullTime(u.UpdatedAt),
	)
	if err != nil {
		return 0, fmt.Errorf("insert user: %w", err)
	}
	userID, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get inserted user id: %w", err)
	}
	if _, err := exec.ExecContext(
		ctx,
		`INSERT INTO user_roles (user_id, role_id) VALUES (?, ?)`,
		userID, roleID,
	); err != nil {
		return 0, fmt.Errorf("insert user_role: %w", err)
	}
	return userID, nil
}

func (r *SQLUserRepository) UpdateLastLogin(ctx context.Context, userID int64, lastLoginAt, updatedAt time.Time) error {
	if _, err := txOrDB(ctx, r.db).ExecContext(
		ctx,
		`UPDATE users SET last_login_at = ?, updated_at = ? WHERE id = ?`,
		lastLoginAt, updatedAt, userID,
	); err != nil {
		return fmt.Errorf("update user last_login_at: %w", err)
	}
	return nil
}

func (r *SQLUserRepository) UpdateGoogleLink(ctx context.Context, u *User) error {
	if _, err := txOrDB(ctx, r.db).ExecContext(
		ctx,
		`UPDATE users SET email_verified_at = ?, provider_id = ?, auth_provider = ?, avatar_url = ?, updated_at = ? WHERE id = ?`,
		sqlNullTime(u.EmailVerifiedAt),
		sqlNullString(u.ProviderID),
		sqlNullString(u.AuthProvider),
		sqlNullString(u.AvatarURL),
		sqlNullTime(u.UpdatedAt),
		u.ID,
	); err != nil {
		return fmt.Errorf("update user google link: %w", err)
	}
	return nil
}

func (r *SQLUserRepository) UpdateProfile(ctx context.Context, userID int64, fullName string, phone *string, updatedAt time.Time) error {
	if _, err := txOrDB(ctx, r.db).ExecContext(
		ctx,
		`UPDATE users SET full_name = ?, phone = ?, updated_at = ? WHERE id = ?`,
		fullName, sqlNullString(phone), updatedAt, userID,
	); err != nil {
		return fmt.Errorf("update user profile: %w", err)
	}
	return nil
}

func (r *SQLUserRepository) UpdatePassword(ctx context.Context, userID int64, passwordHash string, emailVerifiedAt *time.Time, updatedAt time.Time) error {
	if emailVerifiedAt != nil {
		if _, err := txOrDB(ctx, r.db).ExecContext(
			ctx,
			`UPDATE users SET password_hash = ?, email_verified_at = COALESCE(email_verified_at, ?), updated_at = ? WHERE id = ?`,
			passwordHash, *emailVerifiedAt, updatedAt, userID,
		); err != nil {
			return fmt.Errorf("update user password and verification: %w", err)
		}
		return nil
	}
	if _, err := txOrDB(ctx, r.db).ExecContext(
		ctx,
		`UPDATE users SET password_hash = ?, updated_at = ? WHERE id = ?`,
		passwordHash, updatedAt, userID,
	); err != nil {
		return fmt.Errorf("update user password: %w", err)
	}
	return nil
}

// SQLRefreshTokenRepository implements RefreshTokenRepository backed by MySQL.
type SQLRefreshTokenRepository struct {
	db *sql.DB
}

// NewSQLRefreshTokenRepository creates a SQLRefreshTokenRepository.
func NewSQLRefreshTokenRepository(db *sql.DB) *SQLRefreshTokenRepository {
	return &SQLRefreshTokenRepository{db: db}
}

// hashRefreshToken computes the SHA-256 hex digest (64 chars) stored in refresh_tokens.token
// so plaintext JWTs never sit in the database and long RFC-5321 emails cannot overflow varchar(512).
func hashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (r *SQLRefreshTokenRepository) Create(ctx context.Context, rt *RefreshToken) (int64, error) {
	res, err := txOrDB(ctx, r.db).ExecContext(
		ctx,
		`INSERT INTO refresh_tokens (user_id, token, expiry_date, is_revoked, created_at) VALUES (?, ?, ?, b'0', ?)`,
		rt.UserID, hashRefreshToken(rt.Token), rt.ExpiryDate, sqlNullTime(rt.CreatedAt),
	)
	if err != nil {
		return 0, fmt.Errorf("insert refresh token: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get inserted refresh token id: %w", err)
	}
	return id, nil
}

func (r *SQLRefreshTokenRepository) FindWithLockByToken(ctx context.Context, token string) (*RefreshToken, error) {
	var (
		rt        RefreshToken
		createdAt sql.NullTime
	)
	err := txOrDB(ctx, r.db).QueryRowContext(
		ctx,
		`SELECT id, user_id, token, expiry_date, COALESCE(is_revoked = b'1', 0), created_at
		 FROM refresh_tokens
		 WHERE token = ?
		 ORDER BY id ASC
		 FOR UPDATE`,
		hashRefreshToken(token),
	).Scan(&rt.ID, &rt.UserID, &rt.Token, &rt.ExpiryDate, &rt.IsRevoked, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find refresh token with lock: %w", err)
	}
	rt.CreatedAt = nullableTimePtr(createdAt)
	return &rt, nil
}

func (r *SQLRefreshTokenRepository) RevokeByID(ctx context.Context, id int64) error {
	if _, err := txOrDB(ctx, r.db).ExecContext(
		ctx,
		`UPDATE refresh_tokens SET is_revoked = b'1' WHERE id = ?`,
		id,
	); err != nil {
		return fmt.Errorf("revoke refresh token by id: %w", err)
	}
	return nil
}

func (r *SQLRefreshTokenRepository) RevokeByToken(ctx context.Context, token string) error {
	if _, err := txOrDB(ctx, r.db).ExecContext(
		ctx,
		`UPDATE refresh_tokens SET is_revoked = b'1' WHERE token = ? AND is_revoked = b'0'`,
		hashRefreshToken(token),
	); err != nil {
		return fmt.Errorf("revoke refresh token by value: %w", err)
	}
	return nil
}

func (r *SQLRefreshTokenRepository) RevokeAllByUserID(ctx context.Context, userID int64) (int64, error) {
	res, err := txOrDB(ctx, r.db).ExecContext(
		ctx,
		`UPDATE refresh_tokens SET is_revoked = b'1' WHERE user_id = ? AND is_revoked = b'0'`,
		userID,
	)
	if err != nil {
		return 0, fmt.Errorf("revoke all refresh tokens for user: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("rows affected revoking user refresh tokens: %w", err)
	}
	return affected, nil
}

func (r *SQLRefreshTokenRepository) DeleteExpiredOrOldRevoked(ctx context.Context, now, revokedCutoff time.Time) (int64, error) {
	res, err := txOrDB(ctx, r.db).ExecContext(
		ctx,
		`DELETE FROM refresh_tokens WHERE expiry_date < ? OR (is_revoked = b'1' AND created_at < ?)`,
		now, revokedCutoff,
	)
	if err != nil {
		return 0, fmt.Errorf("purge expired or old revoked refresh tokens: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("rows affected purging refresh tokens: %w", err)
	}
	return affected, nil
}

// SQLEmailOTPRepository implements EmailOTPRepository backed by MySQL.
type SQLEmailOTPRepository struct {
	db *sql.DB
}

// NewSQLEmailOTPRepository creates a SQLEmailOTPRepository.
func NewSQLEmailOTPRepository(db *sql.DB) *SQLEmailOTPRepository {
	return &SQLEmailOTPRepository{db: db}
}

func (r *SQLEmailOTPRepository) FindWithLockByEmailAndPurpose(ctx context.Context, email string, purpose domain.OtpPurpose) (*EmailOTP, error) {
	var (
		rec                 EmailOTP
		purposeStr          string
		otpHash             sql.NullString
		expiresAt           sql.NullTime
		resetTokenHash      sql.NullString
		resetTokenExpiresAt sql.NullTime
		blockedUntil        sql.NullTime
		windowStartAt       sql.NullTime
		lastSentAt          sql.NullTime
		usedAt              sql.NullTime
		createdAt           sql.NullTime
		updatedAt           sql.NullTime
	)
	err := txOrDB(ctx, r.db).QueryRowContext(
		ctx,
		`SELECT id, email, purpose, otp_hash, expires_at, reset_token_hash, reset_token_expires_at,
		        failed_attempts, blocked_until, send_count_window, window_start_at, last_sent_at,
		        used_at, created_at, updated_at
		 FROM email_otps
		 WHERE email = ? AND purpose = ?
		 ORDER BY id ASC
		 FOR UPDATE`,
		email, string(purpose),
	).Scan(
		&rec.ID, &rec.Email, &purposeStr, &otpHash, &expiresAt, &resetTokenHash, &resetTokenExpiresAt,
		&rec.FailedAttempts, &blockedUntil, &rec.SendCountWindow, &windowStartAt, &lastSentAt,
		&usedAt, &createdAt, &updatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("find email_otp with lock: %w", err)
	}
	rec.Purpose = domain.OtpPurpose(purposeStr)
	rec.OTPHash = nullableStrPtr(otpHash)
	rec.ExpiresAt = nullableTimePtr(expiresAt)
	rec.ResetTokenHash = nullableStrPtr(resetTokenHash)
	rec.ResetTokenExpiresAt = nullableTimePtr(resetTokenExpiresAt)
	rec.BlockedUntil = nullableTimePtr(blockedUntil)
	rec.WindowStartAt = nullableTimePtr(windowStartAt)
	rec.LastSentAt = nullableTimePtr(lastSentAt)
	rec.UsedAt = nullableTimePtr(usedAt)
	rec.CreatedAt = nullableTimePtr(createdAt)
	rec.UpdatedAt = nullableTimePtr(updatedAt)
	return &rec, nil
}

func (r *SQLEmailOTPRepository) InsertInitial(ctx context.Context, email string, purpose domain.OtpPurpose, now time.Time) (int64, error) {
	res, err := txOrDB(ctx, r.db).ExecContext(
		ctx,
		`INSERT INTO email_otps (email, purpose, failed_attempts, send_count_window, created_at, updated_at)
		 VALUES (?, ?, 0, 0, ?, ?)`,
		email, string(purpose), now, now,
	)
	if err != nil {
		return 0, fmt.Errorf("insert initial email_otp: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get inserted email_otp id: %w", err)
	}
	return id, nil
}

func (r *SQLEmailOTPRepository) Update(ctx context.Context, otp *EmailOTP) error {
	if _, err := txOrDB(ctx, r.db).ExecContext(
		ctx,
		`UPDATE email_otps
		 SET otp_hash = ?, expires_at = ?, reset_token_hash = ?, reset_token_expires_at = ?,
		     failed_attempts = ?, blocked_until = ?, send_count_window = ?, window_start_at = ?,
		     last_sent_at = ?, used_at = ?, updated_at = ?
		 WHERE id = ?`,
		sqlNullString(otp.OTPHash),
		sqlNullTime(otp.ExpiresAt),
		sqlNullString(otp.ResetTokenHash),
		sqlNullTime(otp.ResetTokenExpiresAt),
		otp.FailedAttempts,
		sqlNullTime(otp.BlockedUntil),
		otp.SendCountWindow,
		sqlNullTime(otp.WindowStartAt),
		sqlNullTime(otp.LastSentAt),
		sqlNullTime(otp.UsedAt),
		sqlNullTime(otp.UpdatedAt),
		otp.ID,
	); err != nil {
		return fmt.Errorf("update email_otp: %w", err)
	}
	return nil
}

func (r *SQLEmailOTPRepository) PurgeStale(ctx context.Context, cutoff time.Time) (int64, error) {
	res, err := txOrDB(ctx, r.db).ExecContext(
		ctx,
		`DELETE FROM email_otps
		 WHERE (expires_at IS NULL OR expires_at < ?)
		   AND (reset_token_expires_at IS NULL OR reset_token_expires_at < ?)
		   AND (blocked_until IS NULL OR blocked_until < ?)`,
		cutoff, cutoff, cutoff,
	)
	if err != nil {
		return 0, fmt.Errorf("purge stale email_otps: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("rows affected purging email_otps: %w", err)
	}
	return affected, nil
}

// SQLNotificationCreator implements NotificationCreator matching NotificationServiceImpl.createNotificationSafe.
type SQLNotificationCreator struct {
	db  *sql.DB
	log *slog.Logger
	now func() time.Time
}

// NewSQLNotificationCreator creates a SQLNotificationCreator.
func NewSQLNotificationCreator(db *sql.DB, log *slog.Logger) *SQLNotificationCreator {
	if log == nil {
		log = slog.Default()
	}
	return &SQLNotificationCreator{db: db, log: log, now: time.Now}
}

func (n *SQLNotificationCreator) CreateNotificationSafe(
	ctx context.Context,
	userID int64,
	title, message string,
	notifType domain.NotificationType,
	metadata map[string]any,
) {
	if n == nil || n.db == nil {
		return
	}
	var metaArg sql.NullString
	if len(metadata) > 0 {
		raw, err := json.Marshal(metadata)
		if err != nil {
			n.log.Warn("Failed to marshal notification metadata", "user_id", userID, "error", err)
			return
		}
		metaArg = sql.NullString{String: string(raw), Valid: true}
	}
	if _, err := txOrDB(ctx, n.db).ExecContext(
		ctx,
		`INSERT INTO notifications (user_id, title, message, type, metadata, is_read, created_at)
		 VALUES (?, ?, ?, ?, ?, b'0', ?)`,
		userID, title, message, string(notifType), metaArg, n.now(),
	); err != nil {
		n.log.Warn("Failed to create best-effort notification", "user_id", userID, "type", notifType, "error", err)
	}
}

func isMySQLDupEntry(err error, hints ...string) bool {
	var mysqlErr *mysql.MySQLError
	if !errors.As(err, &mysqlErr) || mysqlErr.Number != 1062 {
		return false
	}
	if len(hints) == 0 {
		return true
	}
	msg := strings.ToLower(mysqlErr.Message)
	for _, h := range hints {
		if strings.Contains(msg, strings.ToLower(h)) {
			return true
		}
	}
	return false
}

func nullableStrPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func nullableTimePtr(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	v := nt.Time
	return &v
}

func sqlNullString(p *string) sql.NullString {
	if p == nil {
		return sql.NullString{}
	}
	return sql.NullString{String: *p, Valid: true}
}

func sqlNullTime(p *time.Time) sql.NullTime {
	if p == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: *p, Valid: true}
}
