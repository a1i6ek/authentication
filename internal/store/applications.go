package store

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/a1i6ek/vard/internal/domain/model"
	"github.com/a1i6ek/vard/internal/infrastructure/cache"
)

type ApplicationQuery struct {
	Search  string
	Profile model.Profile
	Enabled *bool
	Only    []uuid.UUID
	Limit   int
	Offset  int
}

func (s *Store) Applications(ctx context.Context, q ApplicationQuery) ([]model.Application, int64, error) {
	query := s.db.WithContext(ctx).Model(&model.Application{})

	if search := strings.TrimSpace(q.Search); search != "" {
		like := contains(search)
		query = query.Where(
			"LOWER(name) LIKE ? OR LOWER(description) LIKE ? OR LOWER(client_id) LIKE ?",
			like, like, like,
		)
	}

	if q.Profile != "" {
		query = query.Where("profile = ?", q.Profile)
	}

	if q.Enabled != nil {
		query = query.Where("is_enabled = ?", *q.Enabled)
	}

	if q.Only != nil {
		if len(q.Only) == 0 {
			return []model.Application{}, 0, nil
		}
		query = query.Where("id IN ?", q.Only)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var apps []model.Application
	err := query.Order("LOWER(name), created_at").Limit(q.Limit).Offset(q.Offset).Find(&apps).Error

	return apps, total, err
}

func (s *Store) Application(ctx context.Context, id uuid.UUID) (*model.Application, error) {
	var app model.Application
	if err := s.db.WithContext(ctx).First(&app, "id = ?", id).Error; err != nil {
		return nil, translate(err)
	}

	return &app, nil
}

func (s *Store) ApplicationRoleCounts(ctx context.Context) (map[uuid.UUID]int64, error) {
	return s.countBy(ctx, "user_roles", "application_id", nil)
}

func (s *Store) CreateApplication(ctx context.Context, app *model.Application) error {
	return translate(s.db.WithContext(ctx).Create(app).Error)
}

func (s *Store) SaveApplication(ctx context.Context, app *model.Application) error {
	// last_used_at is the token endpoint's to write: a save from the panel
	// would put back what it read.
	return s.forgetting(ctx, translate(s.db.WithContext(ctx).Omit("last_used_at").Save(app).Error), cache.Clients, cache.Admins)
}

func (s *Store) DeleteApplication(ctx context.Context, app *model.Application) error {
	// Administrators with a role scoped to it lose that role, so every one of
	// them is read again.
	return s.forgetting(ctx, s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		roles := "SELECT id FROM user_roles WHERE application_id = @id"

		statements := []string{
			"DELETE FROM user_role_members WHERE user_role_id IN (" + roles + ")",
			"DELETE FROM user_role_inherits WHERE role_id IN (" + roles + ") OR inherited_role_id IN (" + roles + ")",
			"DELETE FROM user_role_api_scopes WHERE user_role_id IN (" + roles + ")",
			"DELETE FROM user_roles WHERE application_id = @id",
			"DELETE FROM admin_role_assignments WHERE application_id = @id",
			"DELETE FROM application_api_scopes WHERE application_id = @id",
			"DELETE FROM application_apis WHERE application_id = @id",
		}

		for _, statement := range statements {
			if err := tx.Exec(statement, map[string]any{"id": app.ID}).Error; err != nil {
				return err
			}
		}

		return tx.Delete(app).Error
	}), cache.Clients, cache.Admins, cache.Grants)
}

func (s *Store) ApplicationByClientID(ctx context.Context, clientID string) (*model.Application, error) {
	kept, err := cached(ctx, s, cache.Clients, "client_id:"+clientID, func() (client, error) {
		var app model.Application
		if err := s.db.WithContext(ctx).First(&app, "client_id = ?", clientID).Error; err != nil {
			return client{}, translate(err)
		}

		return client{Application: app, SecretHash: app.ClientSecretHash, PreviousSecretHash: app.PreviousSecretHash}, nil
	})
	if err != nil {
		return nil, err
	}

	app := kept.Application
	app.ClientSecretHash = kept.SecretHash
	app.PreviousSecretHash = kept.PreviousSecretHash

	return &app, nil
}

// client is how an application is cached, including its secret hash (a SHA-256
// of a random secret) which the model omits from JSON.
type client struct {
	Application model.Application `json:"application"`
	SecretHash  string            `json:"secret_hash"`
	// PreviousSecretHash is the replaced secret's while its overlap lasts:
	// without it a cached client would refuse the old secret early.
	PreviousSecretHash string `json:"previous_secret_hash"`
}

// AppAssociations are the builds of every enabled mobile app: its iOS app
// IDs and its Android packages, for the association files the sign-in
// origin publishes.
func (s *Store) AppAssociations(ctx context.Context) ([]string, model.AndroidApps, error) {
	var apps []model.Application
	err := s.db.WithContext(ctx).Select("ios_app_ids", "android_apps").
		Where("profile = ? AND is_enabled", model.ProfileNative).
		Where("ios_app_ids IS NOT NULL OR android_apps IS NOT NULL").
		Order("created_at").Find(&apps).Error
	if err != nil {
		return nil, nil, err
	}

	ios, android := []string{}, model.AndroidApps{}
	for _, app := range apps {
		ios = append(ios, app.IOSAppIDs...)
		android = append(android, app.AndroidApps...)
	}
	return ios, android, nil
}

// ApplicationAuditLog is what was done to the application, newest first:
// changes, credentials, API access.
func (s *Store) ApplicationAuditLog(ctx context.Context, applicationID uuid.UUID, limit int) ([]model.AuditLog, error) {
	var events []model.AuditLog
	err := s.db.WithContext(ctx).
		Where("target_type = ? AND target_id = ?", "application", applicationID.String()).
		Order("created_at DESC").
		Limit(limit).
		Find(&events).Error

	return events, err
}

// touchEvery is how stale an application's last use may get: often enough to
// say when it last got a token, rarely enough not to write on every request.
const touchEvery = time.Minute

// TouchApplication records that the application just got a token, at most
// once a minute. It forgets no cache: nothing a request decides reads it.
func (s *Store) TouchApplication(ctx context.Context, applicationID uuid.UUID, now time.Time) error {
	return s.db.WithContext(ctx).Exec(
		"UPDATE applications SET last_used_at = ? WHERE id = ? AND (last_used_at IS NULL OR last_used_at < ?)",
		now, applicationID, now.Add(-touchEvery),
	).Error
}
