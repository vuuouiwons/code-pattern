package model

// Data represents a data record persisted in the database.
type Data struct {
	ID    uint   `gorm:"primaryKey;autoIncrement" json:"id"`
	Data1 string `gorm:"type:text" json:"data1"`
	Data2 string `gorm:"type:text" json:"data2"`
	Data3 string `gorm:"type:text" json:"data3"`
}
