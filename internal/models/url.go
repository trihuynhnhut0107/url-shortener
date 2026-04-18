package models

import "time"

type URL struct {
	// 8-byte BigInt PK (Automatic in GORM for 'ID' field)
	ID uint `gorm:"primaryKey"`

	// 6-byte Short Code (Now with a UNIQUE INDEX for fast lookup)
	ShortCode string `gorm:"uniqueIndex;type:varchar(10);not null"`

	OriginalURL string    `gorm:"type:text;not null"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
}
