package store

import (
	"context"
	"errors"
	"reflect"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// updateSettings changes a settings table's one row, read locked and written
// in one transaction, so two saves at once each keep their fields. change
// reports whether anything changed; nothing is written if not, or on error.
// A table with no row starts from fallback.
func updateSettings[T any](ctx context.Context, s *Store, fallback func() T, change func(*T) (bool, error)) (*T, error) {
	return updateSettingsWith(ctx, s, fallback, func(_ *gorm.DB, row *T) (bool, error) {
		return change(row)
	})
}

// updateSettingsWith is updateSettings for a change that writes other rows
// too: it gets the transaction, so they are written with the settings row or
// not at all.
func updateSettingsWith[T any](ctx context.Context, s *Store, fallback func() T, change func(*gorm.DB, *T) (bool, error)) (*T, error) {
	var row T

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Order("created_at").First(&row).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			row = fallback()
		case err != nil:
			return err
		}

		changed, err := change(tx, &row)
		if err != nil || !changed {
			return err
		}

		return tx.Save(&row).Error
	})
	if err != nil {
		return nil, translate(err)
	}

	return &row, nil
}

// unsaved is a settings row that knows whether the panel has saved it.
type unsaved[T any] interface {
	*T
	Saved() bool
}

// seedSettings writes what configuration says into a settings table's one row
// while no administrator has saved it: made when missing, rewritten while
// unsaved. build gets the row as it stands, its id kept for anything sealed to
// it, and makes it what configuration says. A rewrite leaves created_at and
// updated_at alone, so the row stays unsaved until the first save in the
// panel. It reports whether configuration still decides the row: false once
// the panel has saved it.
func seedSettings[T any, P unsaved[T]](ctx context.Context, s *Store, fallback func() T, build func(*T) error) (bool, error) {
	decides := true

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row T
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Order("created_at").First(&row).Error
		switch {
		case errors.Is(err, gorm.ErrRecordNotFound):
			row = fallback()
			if err := build(&row); err != nil {
				return err
			}
			return tx.Create(&row).Error
		case err != nil:
			return err
		}

		if P(&row).Saved() {
			decides = false
			return nil
		}

		before := row
		if err := build(&row); err != nil {
			return err
		}
		if reflect.DeepEqual(before, row) {
			return nil
		}

		return tx.Model(&row).Select("*").Omit("id", "created_at", "updated_at").UpdateColumns(&row).Error
	})

	return decides && err == nil, translate(err)
}
