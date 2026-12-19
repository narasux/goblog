// Package migration stores all database migrations
package migration

import (
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"

	"github.com/narasux/goblog/pkg/infras/database"
	"github.com/narasux/goblog/pkg/model"
)

func init() {
	// Do Not Edit Migration ID!
	migrationID := "20261219_100000"

	database.RegisterMigration(&gormigrate.Migration{
		ID: migrationID,
		Migrate: func(tx *gorm.DB) error {
			logApplying(migrationID)

			if err := tx.AutoMigrate(&model.Comment{}); err != nil {
				return err
			}
			// 审核机制上线前已存在的评论默认视为审核通过，避免历史评论突然不可见
			return tx.Model(&model.Comment{}).
				Where("status = ?", model.CommentStatusPending).
				Update("status", model.CommentStatusApproved).Error
		},
		Rollback: func(tx *gorm.DB) error {
			logRollingBack(migrationID)

			return tx.Migrator().DropColumn(&model.Comment{}, "status")
		},
	})
}
