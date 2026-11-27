package repository

import (
	"context"
	"fmt"

	"xorm.io/xorm"

	"github.com/zuiwuchang/wordscard/internal/model"
)

type DeckRepository interface {
	Create(ctx context.Context, deck *model.Deck) error
	GetByID(ctx context.Context, id int64) (*model.Deck, error)
	ListByOwner(ctx context.Context, ownerID int64, limit, offset int) ([]*model.Deck, error)
	ListPublic(ctx context.Context, limit, offset int) ([]*model.Deck, error)
	Update(ctx context.Context, deck *model.Deck) error
	SoftDelete(ctx context.Context, id, ownerID int64) error
}

type xormDeckRepository struct {
	engine *xorm.Engine
}

func NewXormDeckRepository(engine *xorm.Engine) DeckRepository {
	return &xormDeckRepository{engine: engine}
}

func (r *xormDeckRepository) Create(ctx context.Context, deck *model.Deck) error {
	affected, err := r.engine.Context(ctx).Insert(deck)
	if err != nil {
		return fmt.Errorf("insert deck: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("insert deck: no rows affected")
	}
	return nil
}

func (r *xormDeckRepository) GetByID(ctx context.Context, id int64) (*model.Deck, error) {
	var deck model.Deck
	has, err := r.engine.Context(ctx).ID(id).Get(&deck)
	if err != nil {
		return nil, fmt.Errorf("get deck by id: %w", err)
	}
	if !has {
		return nil, ErrNotFound
	}
	return &deck, nil
}

func (r *xormDeckRepository) ListByOwner(ctx context.Context, ownerID int64, limit, offset int) ([]*model.Deck, error) {
	decks := make([]*model.Deck, 0)
	err := r.engine.Context(ctx).
		Where("owner_id = ?", ownerID).
		Desc("id").
		Limit(limit, offset).
		Find(&decks)
	if err != nil {
		return nil, fmt.Errorf("list decks by owner: %w", err)
	}
	return decks, nil
}

func (r *xormDeckRepository) ListPublic(ctx context.Context, limit, offset int) ([]*model.Deck, error) {
	decks := make([]*model.Deck, 0)
	err := r.engine.Context(ctx).
		Where("visibility = ?", model.DeckVisibilityPublic).
		Desc("id").
		Limit(limit, offset).
		Find(&decks)
	if err != nil {
		return nil, fmt.Errorf("list public decks: %w", err)
	}
	return decks, nil
}

func (r *xormDeckRepository) SoftDelete(ctx context.Context, id, ownerID int64) error {
	affected, err := r.engine.Context(ctx).
		ID(id).
		Where("owner_id = ?", ownerID).
		Delete(new(model.Deck))
	if err != nil {
		return fmt.Errorf("soft delete deck: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *xormDeckRepository) Update(ctx context.Context, deck *model.Deck) error {
	affected, err := r.engine.Context(ctx).
		ID(deck.ID).
		Where("owner_id = ?", deck.OwnerID).
		Cols("title", "description", "source_lang", "target_lang", "visibility").
		Update(deck)
	if err != nil {
		return fmt.Errorf("update deck: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
