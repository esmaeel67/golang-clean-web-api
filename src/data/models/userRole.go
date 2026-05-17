package models

type UserRole struct {
	BaseModel

	User User `gorm:"foreignKey:UserId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	Role Role `gorm:"foreignKey:RoleId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`

	UserId int
	RoleId int
}
