package model

import "time"

type Card struct {
	ID              int64     `xorm:"'id' pk autoincr" json:"id"`
	DeckID          int64     `xorm:"'deck_id' bigint notnull index" json:"deck_id"`
	ImageURL        string    `xorm:"'image_url' varchar(512) notnull" json:"image_url"`
	Word            string    `xorm:"'word' varchar(128) notnull index" json:"word"`
	WordPhonetic    string    `xorm:"'word_phonetic' varchar(128) notnull" json:"word_phonetic"`
	Definition      string    `xorm:"'definition' text notnull" json:"definition"`
	ExampleSentence string    `xorm:"'example_sentence' text notnull" json:"example_sentence"`
	ExamplePhonetic string    `xorm:"'example_phonetic' text notnull" json:"example_phonetic"`
	SortOrder       int       `xorm:"'sort_order' int notnull default 0 index" json:"sort_order"`
	CreatedAt       time.Time `xorm:"'created_at' datetime notnull created" json:"created_at"`
	UpdatedAt       time.Time `xorm:"'updated_at' datetime notnull updated" json:"updated_at"`
	DeletedAt       time.Time `xorm:"'deleted_at' datetime deleted" json:"-"`
}

func (Card) TableName() string {
	return "cards"
}
