package model

import "time"

type UserDeck struct {
	ID           int64      `xorm:"'id' pk autoincr" json:"id"`
	UserID       int64      `xorm:"'user_id' bigint notnull unique(uk_user_deck)" json:"user_id"`
	DeckID       int64      `xorm:"'deck_id' bigint notnull unique(uk_user_deck)" json:"deck_id"`
	IsFavorited  bool       `xorm:"'is_favorited' bool notnull default false index" json:"is_favorited"`
	FavoritedAt  *time.Time `xorm:"'favorited_at' datetime null" json:"favorited_at,omitempty"`
	IsGoal       bool       `xorm:"'is_goal' bool notnull default false index" json:"is_goal"`
	GoalSetAt    *time.Time `xorm:"'goal_set_at' datetime null" json:"goal_set_at,omitempty"`
	GoalPriority int        `xorm:"'goal_priority' int notnull default 0" json:"goal_priority"`
	CreatedAt    time.Time  `xorm:"'created_at' datetime notnull created" json:"created_at"`
	UpdatedAt    time.Time  `xorm:"'updated_at' datetime notnull updated" json:"updated_at"`
}

func (UserDeck) TableName() string {
	return "user_decks"
}
