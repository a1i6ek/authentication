package database

import (
	"github.com/prometheus/client_golang/prometheus/collectors"
	"gorm.io/gorm"

	"github.com/a1i6ek/authentication/internal/metrics"
	"github.com/a1i6ek/authentication/internal/model"
)

// Watch measures the server's connection pool.
func Watch(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return metrics.Watch(collectors.NewDBStatsCollector(sqlDB, "postgres"))
}

// countEvents counts each activity log entry as it is written, however it is
// written: in a transaction of its own or beside the change it records.
func countEvents(db *gorm.DB) error {
	return db.Callback().Create().After("gorm:create").Register("metrics:events", countEvent)
}

func countEvent(db *gorm.DB) {
	if db.Error != nil {
		return
	}
	switch written := db.Statement.Dest.(type) {
	case *model.AuditLog:
		metrics.Events.WithLabelValues(written.Action).Inc()
	case []model.AuditLog:
		for _, entry := range written {
			metrics.Events.WithLabelValues(entry.Action).Inc()
		}
	}
}
