package model

import "time"

type User struct {
    ID           uint      `gorm:"primaryKey" json:"id"`
    Name         string    `gorm:"size:100" json:"name"`
    Email        string    `gorm:"size:150;unique" json:"email"`
    PasswordHash string    `gorm:"size:255" json:"-"`
    Role         string    `gorm:"type:enum('business','consumer')" json:"role"`
    PhoneNumber  string    `gorm:"size:20" json:"phone_number"`
    AvatarURL    string    `gorm:"size:255" json:"avatar_url"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}
