package model

import (
	"time"
)

type UserStatus string

const (
	UserStatusActive   UserStatus = "active"
	UserStatusDisabled UserStatus = "disabled"
)

type User struct {
	ID           int64      `xorm:"'id' pk autoincr" json:"id"`
	Email        string     `xorm:"'email' varchar(255) notnull uniqueIndex" json:"email"`
	Username     string     `xorm:"'username' varchar(64) notnull index" json:"username"`
	PasswordHash string     `xorm:"'password_hash' varchar(255) notnull" json:"-"`
	Role         string     `xorm:"'role' varchar(32) notnull default 'user'" json:"role"`
	Status       UserStatus `xorm:"'status' varchar(32) notnull default 'active' index" json:"status"`
	Locale       string     `xorm:"'locale' varchar(16) notnull default 'zh-TW'" json:"locale"`
	LastLoginAt  *time.Time `xorm:"'last_login_at' datetime null" json:"last_login_at,omitempty"`
	CreatedAt    time.Time  `xorm:"'created_at' datetime notnull created" json:"created_at"`
	UpdatedAt    time.Time  `xorm:"'updated_at' datetime notnull updated" json:"updated_at"`
	DeletedAt    time.Time  `xorm:"'deleted_at' datetime deleted" json:"-"`
}

func (User) TableName() string {
	return "users"
}

func (u User) IsActive() bool {
	return u.Status == UserStatusActive && u.DeletedAt.IsZero()
}
