package model

import "time"

type DeckVisibility string

const (
	DeckVisibilityPrivate DeckVisibility = "private"
	DeckVisibilityPublic  DeckVisibility = "public"
)

type Deck struct {
	ID          int64          `xorm:"'id' pk autoincr" json:"id"`
	OwnerID     int64          `xorm:"'owner_id' bigint notnull index" json:"owner_id"`
	Title       string         `xorm:"'title' varchar(128) notnull" json:"title"`
	Description string         `xorm:"'description' text" json:"description,omitempty"`
	SourceLang  string         `xorm:"'source_lang' varchar(16) notnull index" json:"source_lang"`
	TargetLang  string         `xorm:"'target_lang' varchar(16) notnull index" json:"target_lang"`
	Visibility  DeckVisibility `xorm:"'visibility' varchar(16) notnull default 'private' index" json:"visibility"`
	CardCount   int            `xorm:"'card_count' int notnull default 0" json:"card_count"`
	CreatedAt   time.Time      `xorm:"'created_at' datetime notnull created" json:"created_at"`
	UpdatedAt   time.Time      `xorm:"'updated_at' datetime notnull updated" json:"updated_at"`
	DeletedAt   time.Time      `xorm:"'deleted_at' datetime deleted" json:"-"`
}

func (Deck) TableName() string {
	return "decks"
}
