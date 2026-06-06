package migration

import (
	infraaccount "SwiftFeed/internal/infra/persistence/account"
	infraembedding "SwiftFeed/internal/infra/persistence/embedding"
	infraexposure "SwiftFeed/internal/infra/persistence/exposure"
	infrafeed "SwiftFeed/internal/infra/persistence/feed"
	infrainteraction "SwiftFeed/internal/infra/persistence/interaction"
	inframessage "SwiftFeed/internal/infra/persistence/message"
	infraplayback "SwiftFeed/internal/infra/persistence/playback"
	infrarelation "SwiftFeed/internal/infra/persistence/relation"
	infravideo "SwiftFeed/internal/infra/persistence/video"

	"gorm.io/gorm"
)

func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(
		&infraaccount.UserModel{},
		&infraembedding.VideoEmbeddingModel{},
		&infravideo.VideoModel{},
		&infravideo.VideoStatModel{},
		&infrafeed.InboxModel{},
		&infraexposure.ViewEventModel{},
		&infraexposure.ExposureModel{},
		&infrainteraction.ActionModel{},
		&infrainteraction.CommentModel{},
		&inframessage.MessageModel{},
		&infraplayback.ConfigModel{},
		&infraplayback.QoSLogModel{},
		&infrarelation.FollowModel{},
		&infrarelation.RelationStatModel{},
	); err != nil {
		return err
	}
	if err := infravideo.EnsureStats(db); err != nil {
		return err
	}
	return infrafeed.EnsureTimelineIndex(db)
}
