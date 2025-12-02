package user

import (
	"time"
)

// Role represents user role (Admin or Customer)
type Role struct {
	RoleID int    `gorm:"column:role_id;primaryKey;autoIncrement" json:"role_id"`
	Name   string `gorm:"column:name;size:50;unique;not null" json:"name"`
}

// TableName overrides default table name
func (Role) TableName() string {
	return "roles"
}

// User represents user entity
type User struct {
	UserID    int       `gorm:"column:user_id;primaryKey;autoIncrement" json:"user_id"`
	Email     string    `gorm:"column:email;size:255;unique;not null" json:"email"`
	Password  string    `gorm:"column:password;size:255;not null" json:"-"` // "-" means not shown in JSON
	RoleID    int       `gorm:"column:role_id;not null" json:"role_id"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at;autoUpdateTime" json:"updated_at"`

	// Relation
	Role Role `gorm:"foreignKey:RoleID;references:RoleID" json:"role,omitempty"`
}

// TableName overrides default table name
func (User) TableName() string {
	return "users"
}

// IsAdmin checks if user is admin
func (u *User) IsAdmin() bool {
	return u.RoleID == RoleAdmin
}

// IsCustomer checks if user is customer
func (u *User) IsCustomer() bool {
	return u.RoleID == RoleCustomer
}

func (r *Role) IsAdmin() bool {
	return r.Name == RoleNameAdmin
}

// IsCustomer checks if user is customer
func (r *Role) IsCustomer() bool {
	return r.Name == RoleNameCustomer
}

// Role constants
const (
	RoleAdmin    = 1
	RoleCustomer = 2
)

// Role name constants
const (
	RoleNameAdmin    = "admin"
	RoleNameCustomer = "customer"
)
