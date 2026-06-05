package models

import "time"

type Gearbox struct {
	BaseModel
	Name string `gorm:"size:15;not null;unique"`
}

type CarType struct {
	BaseModel
	Name      string `gorm:"size:15;not null;unique"`
	CarModels []CarModel
}

type Company struct {
	BaseModel
	Name      string  `gorm:"size:15;not null;unique"`
	Country   Country `gorm:"foreignKey:CountryId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	CountryId int
}

type CarModel struct {
	BaseModel
	Name      string  `gorm:"size:15;not null;unique"`
	Company   Company `gorm:"foreignKey:CompanyId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	CompanyId int

	CarType   CarType `gorm:"foreignKey:CarTypeId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	CarTypeId int
	Gearbox   Gearbox `gorm:"foreignKey:GearboxId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	GearboxId int

	CarModelColors     []CarModelColor
	CarModelYears      []CarModelYear
	CarModelProperties []CarModelProperty
	CarModelImages     []CarModelImage
	CarModelComments   []CarModelComment
}

type CarModelColor struct {
	BaseModel
	CarModel   CarModel `gorm:"foreignKey:CarModelId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	CarModelId int

	Color   Color `gorm:"foreignKey:ColorId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	ColorId int
}

type CarModelYear struct {
	BaseModel
	CarModel   CarModel `gorm:"foreignKey:CarModelId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	CarModelId int

	PersianYear          PersianYear `gorm:"foreignKey:PersianYearId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	PersianYearId        int
	CarModelPriceHistory []CarModelPriceHistory
}

type CarModelImage struct {
	BaseModel
	CarModel   CarModel `gorm:"foreignKey:CarModelId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	CarModelId int

	Image   File `gorm:"foreignKey:ImageId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	ImageId int
	IsMain  bool
}

type CarModelPriceHistory struct {
	BaseModel
	CarModelYear   CarModelYear `gorm:"foreignKey:CarModelYearId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	CarModelYearId int
	Price          float64   `gorm:"type:decimal(10,2)"`
	PriceAt        time.Time `gorm:"type:TIMESTAMP with time zone;not null"`
}

type CarModelProperty struct {
	BaseModel
	CarModel   CarModel `gorm:"foreignKey:CarModelId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	CarModelId int

	Property   Property `gorm:"foreignKey:PropertyId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	PropertyId int

	Value string `gorm:"size:100;type:string;not null"`
}

type CarModelComment struct {
	BaseModel
	CarModel   CarModel `gorm:"foreignKey:CarModelId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	CarModelId int

	User    User `gorm:"foreignKey:UserId;constraint:OnUpdate:NO ACTION;ON DELETE:NO ACTION"`
	UserId  int
	Message string `gorm:"type:text"`
}
