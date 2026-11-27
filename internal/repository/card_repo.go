package repository

import (
	"context"
	"fmt"

	"xorm.io/xorm"

	"github.com/zuiwuchang/wordscard/internal/model"
)

type CardRepository interface {
	CreateInDeck(ctx context.Context, card *model.Card) error
	GetByID(ctx context.Context, id int64) (*model.Card, error)
	ListByDeckID(ctx context.Context, deckID int64, limit, offset int) ([]*model.Card, error)
	UpdateInDeck(ctx context.Context, card *model.Card) error
	SoftDeleteInDeck(ctx context.Context, id, deckID int64) error
}

type xormCardRepository struct {
	engine *xorm.Engine
}

func NewXormCardRepository(engine *xorm.Engine) CardRepository {
	return &xormCardRepository{engine: engine}
}

func (r *xormCardRepository) CreateInDeck(ctx context.Context, card *model.Card) error {
	session := r.engine.NewSession().Context(ctx)
	defer session.Close()

	if err := session.Begin(); err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	affected, err := session.Insert(card)
	if err != nil {
		_ = session.Rollback()
		return fmt.Errorf("insert card: %w", err)
	}
	if affected == 0 {
		_ = session.Rollback()
		return fmt.Errorf("insert card: no rows affected")
	}

	deckAffected, err := session.ID(card.DeckID).
		Incr("card_count", 1).
		Update(new(model.Deck))
	if err != nil {
		_ = session.Rollback()
		return fmt.Errorf("increment deck card_count: %w", err)
	}
	if deckAffected == 0 {
		_ = session.Rollback()
		return fmt.Errorf("increment deck card_count: %w", ErrNotFound)
	}

	if err := session.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

func (r *xormCardRepository) GetByID(ctx context.Context, id int64) (*model.Card, error) {
	var card model.Card
	has, err := r.engine.Context(ctx).ID(id).Get(&card)
	if err != nil {
		return nil, fmt.Errorf("get card by id: %w", err)
	}
	if !has {
		return nil, ErrNotFound
	}
	return &card, nil
}

func (r *xormCardRepository) ListByDeckID(ctx context.Context, deckID int64, limit, offset int) ([]*model.Card, error) {
	cards := make([]*model.Card, 0)
	err := r.engine.Context(ctx).
		Where("deck_id = ?", deckID).
		Asc("sort_order").
		Asc("id").
		Limit(limit, offset).
		Find(&cards)
	if err != nil {
		return nil, fmt.Errorf("list cards by deck_id: %w", err)
	}
	return cards, nil
}

func (r *xormCardRepository) SoftDeleteInDeck(ctx context.Context, id, deckID int64) error {
	session := r.engine.NewSession().Context(ctx)
	defer session.Close()

	if err := session.Begin(); err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}

	affected, err := session.Where("id = ? AND deck_id = ?", id, deckID).Delete(new(model.Card))
	if err != nil {
		_ = session.Rollback()
		return fmt.Errorf("soft delete card: %w", err)
	}
	if affected == 0 {
		_ = session.Rollback()
		return ErrNotFound
	}

	_, err = session.ID(deckID).
		Where("card_count > ?", 0).
		Decr("card_count", 1).
		Update(new(model.Deck))
	if err != nil {
		_ = session.Rollback()
		return fmt.Errorf("decrement deck card_count: %w", err)
	}

	if err := session.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}
func (r *xormCardRepository) UpdateInDeck(ctx context.Context, card *model.Card) error {
	affected, err := r.engine.Context(ctx).
		ID(card.ID).
		Where("deck_id = ?", card.DeckID).
		Cols(
			"image_url",
			"word",
			"word_phonetic",
			"definition",
			"example_sentence",
			"example_phonetic",
			"sort_order",
		).
		Update(card)
	if err != nil {
		return fmt.Errorf("update card in deck: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
