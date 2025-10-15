package model

import "gorm.io/gorm"

type HoneycombHive struct {
	gorm.Model
	HiveID      string    `gorm:"not null;uniqueIndex:idx_hive_honeycomb"`
	HoneycombID uint      `gorm:"not null;index;uniqueIndex:idx_hive_honeycomb"`
	Honeycomb   Honeycomb `gorm:"foreignKey:HoneycombID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

type HoneycombHivePost struct {
	gorm.Model
	HiveID      string    `gorm:"not null;"`
	PostID      string    `gorm:"not null;uniqueIndex:idx_hive_post_honeycomb"`
	HoneycombID uint      `gorm:"not null;index;uniqueIndex:idx_hive_post_honeycomb"`
	Honeycomb   Honeycomb `gorm:"foreignKey:HoneycombID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

type HoneycombExpertPost struct {
	gorm.Model
	PostID      string    `gorm:"not null;uniqueIndex:idx_expert_honeycomb"`
	HoneycombID uint      `gorm:"not null;index;uniqueIndex:idx_expert_honeycomb"`
	Honeycomb   Honeycomb `gorm:"foreignKey:HoneycombID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
}

type ASSOCIATION_TYPE string

const (
	HIVE_ASSOCIATION        ASSOCIATION_TYPE = "hive"
	HIVE_POST_ASSOCIATION   ASSOCIATION_TYPE = "hive_post"
	EXPERT_POST_ASSOCIATION ASSOCIATION_TYPE = "expert_post"
)

func AssociationTypeToModel(associationType ASSOCIATION_TYPE) interface{} {
	switch associationType {
	case HIVE_ASSOCIATION:
		return &HoneycombHive{}
	case HIVE_POST_ASSOCIATION:
		return &HoneycombHivePost{}
	case EXPERT_POST_ASSOCIATION:
		return &HoneycombExpertPost{}
	default:
		return nil
	}
}
