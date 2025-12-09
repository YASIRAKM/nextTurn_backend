package models

type User struct {
	BaseModel
	Name     string `json:"name"`
	Email    string `gorm:"unique;not null" json:"email"`
	Password string `json:"-"`
	Role     string `gorm:"type:enum('user','admin');default:'user'" json:"role"`
}