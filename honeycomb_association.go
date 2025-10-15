package store

import (
	"context"
	"errors"

	"github.com/hivemindd/kit/honeycomb/model"
)

func (p *PostgresStore) DeleteHoneycombAssociations(ctx context.Context, associationType model.ASSOCIATION_TYPE, associationID string) error {
	var modelToDelete interface{}
	switch associationType {
	case model.HIVE_ASSOCIATION:
		modelToDelete = &model.HoneycombHive{}
	case model.HIVE_POST_ASSOCIATION:
		modelToDelete = &model.HoneycombHivePost{}
	case model.EXPERT_POST_ASSOCIATION:
		modelToDelete = &model.HoneycombExpertPost{}
	default:
		return errors.New("unsupported association type")
	}

	query := p.db.WithContext(ctx).Model(modelToDelete)

	switch associationType {
	case model.HIVE_ASSOCIATION:
		query = query.Where("hive_id = ?", associationID)
	case model.HIVE_POST_ASSOCIATION:
		query = query.Where("post_id = ?", associationID)
	case model.EXPERT_POST_ASSOCIATION:
		query = query.Where("post_id = ?", associationID)
	}

	res := query.Debug().Unscoped().Delete(modelToDelete)
	if res.Error != nil {
		return res.Error
	}
	return nil
}

func (p *PostgresStore) CreateHoneycombAssociations(ctx context.Context, associationType model.ASSOCIATION_TYPE, associationID string, honeycombIDs []uint) error {
	switch associationType {
	case model.HIVE_ASSOCIATION:
		var records []*model.HoneycombHive
		for _, honeycombID := range honeycombIDs {
			records = append(records, &model.HoneycombHive{
				HiveID:      associationID,
				HoneycombID: honeycombID,
			})
		}
		if len(records) == 0 {
			return nil
		}
		if err := p.db.WithContext(ctx).Debug().Create(records).Error; err != nil {
			return err
		}
		return nil
	case model.HIVE_POST_ASSOCIATION:
		var records []*model.HoneycombHivePost
		for _, honeycombID := range honeycombIDs {
			records = append(records, &model.HoneycombHivePost{
				PostID:      associationID,
				HoneycombID: honeycombID,
			})
		}
		if len(records) == 0 {
			return nil
		}
		if err := p.db.WithContext(ctx).Debug().Create(records).Error; err != nil {
			return err
		}
		return nil
	case model.EXPERT_POST_ASSOCIATION:
		var records []*model.HoneycombExpertPost
		for _, honeycombID := range honeycombIDs {
			records = append(records, &model.HoneycombExpertPost{
				PostID:      associationID,
				HoneycombID: honeycombID,
			})
		}
		if len(records) == 0 {
			return nil
		}
		if err := p.db.WithContext(ctx).Debug().Create(records).Error; err != nil {
			return err
		}
		return nil
	default:
		return errors.New("unsupported association type")
	}
}

func (p *PostgresStore) GetAssociatedHoneycombs(ctx context.Context, associationType model.ASSOCIATION_TYPE, associationID string) ([]model.Honeycomb, error) {
	var honeycombs []model.Honeycomb
	db := p.db.WithContext(ctx).Model(&model.Honeycomb{})

	switch associationType {
	case model.HIVE_ASSOCIATION:
		db = db.Joins("JOIN honeycomb_hives ON honeycomb_hives.honeycomb_id = honeycombs.id").
			Where("honeycomb_hives.hive_id = ?", associationID)
	case model.HIVE_POST_ASSOCIATION:
		db = db.Joins("JOIN honeycomb_hive_posts ON honeycomb_hive_posts.honeycomb_id = honeycombs.id").
			Where("honeycomb_hive_posts.post_id = ?", associationID)
	case model.EXPERT_POST_ASSOCIATION:
		db = db.Joins("JOIN honeycomb_expert_posts ON honeycomb_expert_posts.honeycomb_id = honeycombs.id").
			Where("honeycomb_expert_posts.post_id = ?", associationID)
	default:
		return nil, errors.New("unsupported association type")
	}

	if err := db.Find(&honeycombs).Error; err != nil {
		return nil, err
	}
	return honeycombs, nil
}

func (p *PostgresStore) DeleteAssociatedHoneycombs(ctx context.Context, associationType model.ASSOCIATION_TYPE, associationID string) error {
	var modelToDelete interface{}
	switch associationType {
	case model.HIVE_ASSOCIATION:
		modelToDelete = &model.HoneycombHive{}
	case model.HIVE_POST_ASSOCIATION:
		modelToDelete = &model.HoneycombHivePost{}
	case model.EXPERT_POST_ASSOCIATION:
		modelToDelete = &model.HoneycombExpertPost{}
	default:
		return errors.New("unsupported association type")
	}

	query := p.db.WithContext(ctx).Model(modelToDelete)

	switch associationType {
	case model.HIVE_ASSOCIATION:
		query = query.Where("hive_id = ?", associationID)
	case model.HIVE_POST_ASSOCIATION:
		query = query.Where("post_id = ?", associationID)
	case model.EXPERT_POST_ASSOCIATION:
		query = query.Where("post_id = ?", associationID)
	}

	if err := query.Unscoped().Delete(modelToDelete).Error; err != nil {
		return err
	}
	return nil
}
