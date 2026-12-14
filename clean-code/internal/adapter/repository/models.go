package repository

import "clean-code/internal/domain"

// UserModel is the GORM persistence model for the users table.
// Strictly decoupled from domain.User.
type UserModel struct {
	ID       uint   `gorm:"primaryKey;autoIncrement"`
	Email    string `gorm:"uniqueIndex;not null"`
	Password string `gorm:"not null"`
}

// TableName overrides the default GORM table name.
func (UserModel) TableName() string {
	return "users"
}

func (m UserModel) toDomain() domain.User {
	return domain.User{
		ID:       m.ID,
		Email:    m.Email,
		Password: m.Password,
	}
}

func fromDomainUser(u domain.User) UserModel {
	return UserModel{
		ID:       u.ID,
		Email:    u.Email,
		Password: u.Password,
	}
}

// DataModel is the GORM persistence model for the data table.
// Strictly decoupled from domain.Data.
type DataModel struct {
	ID    uint   `gorm:"primaryKey;autoIncrement"`
	Data1 string `gorm:"column:data1"`
	Data2 string `gorm:"column:data2"`
	Data3 string `gorm:"column:data3"`
}

// TableName overrides the default GORM table name.
func (DataModel) TableName() string {
	return "data"
}

func (m DataModel) toDomain() domain.Data {
	return domain.Data{
		ID:    m.ID,
		Data1: m.Data1,
		Data2: m.Data2,
		Data3: m.Data3,
	}
}

func fromDomainData(d domain.Data) DataModel {
	return DataModel{
		ID:    d.ID,
		Data1: d.Data1,
		Data2: d.Data2,
		Data3: d.Data3,
	}
}
