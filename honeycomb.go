package store

import (
	"context"

	"github.com/hivemindd/kit/docid"
	"github.com/hivemindd/kit/honeycomb/model"
	"gorm.io/gorm/clause"
)

func (p *PostgresStore) CreateHoneycombsIfNotExists(ctx context.Context, honeycombs []string, userID string) ([]model.Honeycomb, error) {
	if len(honeycombs) == 0 {
		return nil, nil
	}

	var toInsert []model.Honeycomb
	for _, name := range honeycombs {
		toInsert = append(toInsert, model.Honeycomb{
			Name:       name,
			CreatedBy:  userID,
			DocumentID: docid.New(),
		})
	}

	if err := p.db.WithContext(ctx).
		Debug().
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "name"}},
			DoNothing: true,
		}).
		Create(&toInsert).Error; err != nil {
		return nil, err
	}

	var result []model.Honeycomb
	if err := p.db.WithContext(ctx).
		Debug().
		Model(&model.Honeycomb{}).
		Where("name IN ?", honeycombs).
		Find(&result).Error; err != nil {
		return nil, err
	}
	return result, nil
}

func (p *PostgresStore) SearchHoneycombs(ctx context.Context, searchKey *string, offset, limit int) ([]model.Honeycomb, error) {
	var honeycombs []model.Honeycomb
	db := p.db.WithContext(ctx).Model(&model.Honeycomb{})

	if searchKey != nil && *searchKey != "" {
		db = db.Where("name ILIKE ?", "%"+*searchKey+"%")
	}

	db = db.Offset(offset).Limit(limit)

	if err := db.Find(&honeycombs).Error; err != nil {
		return nil, err
	}
	return honeycombs, nil
}
