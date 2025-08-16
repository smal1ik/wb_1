package database

type Order struct {
	ID      uint   `gorm:"primaryKey"`
	OrderId string `gorm:"uniqueIndex"`
	Data    []byte `gorm:"type:jsonb"`
}
