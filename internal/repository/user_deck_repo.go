package repository

import (
	"context"
	"fmt"
	"time"

	"xorm.io/xorm"

	"github.com/zuiwuchang/wordscard/internal/model"
)

type UserDeckRepository interface {
	Get(ctx context.Context, userID, deckID int64) (*model.UserDeck, error)
	SetFavorite(ctx context.Context, userID, deckID int64, favorited bool, now time.Time) (*model.UserDeck, error)
	SetGoal(ctx context.Context, userID, deckID int64, isGoal bool, exclusive bool, now time.Time) (*model.UserDeck, error)
	ListFavoritedDecks(ctx context.Context, userID int64, limit, offset int) ([]*model.Deck, error)
	ListGoalDecks(ctx context.Context, userID int64) ([]*model.UserDeck, error)
}

type xormUserDeckRepository struct {
	engine *xorm.Engine
}

func NewXormUserDeckRepository(engine *xorm.Engine) UserDeckRepository {
	return &xormUserDeckRepository{engine: engine}
}

func (r *xormUserDeckRepository) Get(ctx context.Context, userID, deckID int64) (*model.UserDeck, error) {
	var ud model.UserDeck
	has, err := r.engine.Context(ctx).
		Where("user_id = ? AND deck_id = ?", userID, deckID).
		Get(&ud)
	if err != nil {
		return nil, fmt.Errorf("get user_deck: %w", err)
	}
	if !has {
		return nil, ErrNotFound
	}
	return &ud, nil
}

func (r *xormUserDeckRepository) SetFavorite(ctx context.Context, userID, deckID int64, favorited bool, now time.Time) (*model.UserDeck, error) {
	session := r.engine.NewSession().Context(ctx)
	defer session.Close()

	if err := session.Begin(); err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}

	var favAt *time.Time
	if favorited {
		t := now
		favAt = &t
	}

	var existing model.UserDeck
	has, err := session.Where("user_id = ? AND deck_id = ?", userID, deckID).Get(&existing)
	if err != nil {
		_ = session.Rollback()
		return nil, fmt.Errorf("query user_deck: %w", err)
	}

	if !has {
		ud := &model.UserDeck{
			UserID:      userID,
			DeckID:      deckID,
			IsFavorited: favorited,
			FavoritedAt: favAt,
		}
		if _, err := session.Insert(ud); err != nil {
			_ = session.Rollback()
			return nil, fmt.Errorf("insert user_deck favorite: %w", err)
		}
		if err := session.Commit(); err != nil {
			return nil, fmt.Errorf("commit tx: %w", err)
		}
		return ud, nil
	}

	existing.IsFavorited = favorited
	existing.FavoritedAt = favAt

	if _, err := session.ID(existing.ID).
		Cols("is_favorited", "favorited_at").
		Update(&existing); err != nil {
		_ = session.Rollback()
		return nil, fmt.Errorf("update user_deck favorite: %w", err)
	}

	if err := session.Commit(); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}
	return &existing, nil
}

// SetGoal 設定學習目標；exclusive 為 true 時，同一交易內會先取消該使用者其他卡池的 is_goal
func (r *xormUserDeckRepository) SetGoal(ctx context.Context, userID, deckID int64, isGoal bool, exclusive bool, now time.Time) (*model.UserDeck, error) {
	session := r.engine.NewSession().Context(ctx)
	defer session.Close()

	if err := session.Begin(); err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}

	if isGoal && exclusive {
		clearGoal := &model.UserDeck{IsGoal: false}
		if _, err := session.Where("user_id = ? AND deck_id <> ?", userID, deckID).
			Cols("is_goal").
			Update(clearGoal); err != nil {
			_ = session.Rollback()
			return nil, fmt.Errorf("clear other goal decks: %w", err)
		}
	}

	var goalAt *time.Time
	if isGoal {
		t := now
		goalAt = &t
	}

	var existing model.UserDeck
	has, err := session.Where("user_id = ? AND deck_id = ?", userID, deckID).Get(&existing)
	if err != nil {
		_ = session.Rollback()
		return nil, fmt.Errorf("query user_deck: %w", err)
	}

	if !has {
		ud := &model.UserDeck{
			UserID:    userID,
			DeckID:    deckID,
			IsGoal:    isGoal,
			GoalSetAt: goalAt,
		}
		if _, err := session.Insert(ud); err != nil {
			_ = session.Rollback()
			return nil, fmt.Errorf("insert user_deck goal: %w", err)
		}
		if err := session.Commit(); err != nil {
			return nil, fmt.Errorf("commit tx: %w", err)
		}
		return ud, nil
	}

	existing.IsGoal = isGoal
	existing.GoalSetAt = goalAt

	if _, err := session.ID(existing.ID).
		Cols("is_goal", "goal_set_at").
		Update(&existing); err != nil {
		_ = session.Rollback()
		return nil, fmt.Errorf("update user_deck goal: %w", err)
	}

	if err := session.Commit(); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}
	return &existing, nil
}

func (r *xormUserDeckRepository) ListFavoritedDecks(ctx context.Context, userID int64, limit, offset int) ([]*model.Deck, error) {
	decks := make([]*model.Deck, 0)
	err := r.engine.Context(ctx).
		Table(model.Deck{}.TableName()).
		Alias("d").
		Join("INNER", []string{model.UserDeck{}.TableName(), "ud"}, "ud.deck_id = d.id").
		Where("ud.user_id = ? AND ud.is_favorited = ? AND (d.deleted_at IS NULL OR d.deleted_at = '0001-01-01 00:00:00')", userID, true).
		Desc("ud.favorited_at").
		Limit(limit, offset).
		Find(&decks)
	if err != nil {
		return nil, fmt.Errorf("list favorited decks: %w", err)
	}
	return decks, nil
}

func (r *xormUserDeckRepository) ListGoalDecks(ctx context.Context, userID int64) ([]*model.UserDeck, error) {
	goals := make([]*model.UserDeck, 0)
	err := r.engine.Context(ctx).
		Where("user_id = ? AND is_goal = ?", userID, true).
		Desc("goal_priority").
		Asc("goal_set_at").
		Find(&goals)
	if err != nil {
		return nil, fmt.Errorf("list goal decks: %w", err)
	}
	return goals, nil
}
