package migrations

import (
	"time"

	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/constants"
	"github.com/esmaeel67/golang-clean-web-api/data/db"
	"github.com/esmaeel67/golang-clean-web-api/data/models"
	"github.com/esmaeel67/golang-clean-web-api/pkg/logging"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var logger = logging.NewLogger(config.GetConfig())

const countStarExp = "count(*)"

func Up1() {
	database := db.GetDB()
	createTables(database)
	createDefaultUserInformation(database)
	createCountry(database)
	createPropertyCategory(database)
	createCarType(database)
	createGearbox(database)
	createColor(database)
	createYear(database)

}

func createTables(database *gorm.DB) {
	tables := []interface{}{}

	country := models.Country{}
	city := models.City{}
	user := models.User{}
	role := models.Role{}
	userRole := models.UserRole{}

	tables = addNewTable(database, country, tables)
	tables = addNewTable(database, city, tables)
	tables = addNewTable(database, user, tables)
	tables = addNewTable(database, role, tables)
	tables = addNewTable(database, userRole, tables)

	// property
	tables = addNewTable(database, models.PropertyCategory{}, tables)
	tables = addNewTable(database, models.Property{}, tables)
	// car model
	tables = addNewTable(database, models.PersianYear{}, tables)
	tables = addNewTable(database, models.File{}, tables)
	tables = addNewTable(database, models.Company{}, tables)
	tables = addNewTable(database, models.Gearbox{}, tables)
	tables = addNewTable(database, models.Color{}, tables)
	tables = addNewTable(database, models.CarType{}, tables)

	tables = addNewTable(database, models.CarModel{}, tables)
	tables = addNewTable(database, models.CarModelColor{}, tables)
	tables = addNewTable(database, models.CarModelYear{}, tables)
	tables = addNewTable(database, models.CarModelImage{}, tables)
	tables = addNewTable(database, models.CarModelPriceHistory{}, tables)
	tables = addNewTable(database, models.CarModelProperty{}, tables)
	tables = addNewTable(database, models.CarModelComment{}, tables)

	database.Migrator().CreateTable(tables...)
	logger.Info(logging.Postgres, logging.Migration, "Tables created", nil)
}

func addNewTable(database *gorm.DB, model interface{}, tables []interface{}) []interface{} {
	if !database.Migrator().HasTable(model) {
		tables = append(tables, model)
	}
	return tables
}

func createDefaultUserInformation(database *gorm.DB) {

	adminRole := models.Role{Name: constants.AdminRoleName}
	createRoleIfNotExists(database, &adminRole)

	defaultRole := models.Role{Name: constants.DefaultRoleName}
	createRoleIfNotExists(database, &defaultRole)

	adminUser := models.User{Username: constants.DefaultUserName,
		FirstName:    "admin",
		LastName:     "",
		MobileNumber: "09197670000",
		Enabled:      true,
		Email:        "admin@admin.com",
	}
	hashPassword, _ := bcrypt.GenerateFromPassword([]byte("12345678"), bcrypt.DefaultCost)
	adminUser.Password = string(hashPassword)

	createAdminUserIfNotExists(database, &adminUser, adminRole.Id)

}

func createRoleIfNotExists(database *gorm.DB, role *models.Role) {
	exists := 0
	database.Model(&models.Role{}).Select("1").Where("name = ?", role.Name).First(&exists)
	if exists == 0 {
		database.Create(&role)
	}
}

func createAdminUserIfNotExists(database *gorm.DB, user *models.User, roleId int) {
	exists := 0
	database.Model(&models.User{}).Select("1").Where("username = ?", user.Username).First(&exists)
	if exists == 0 {
		database.Create(&user)
		ur := models.UserRole{
			UserId: user.Id,
			RoleId: roleId,
		}
		database.Create(&ur)
	}
}
func createCountry(database *gorm.DB) {
	count := 0

	database.Model(&models.Country{}).Select("count(*)").Find(&count)
	if count == 0 {
		database.Create(&models.Country{
			Name: "Iran",
			Cities: []models.City{
				{Name: "Tehran"},
				{Name: "Isfahan"},
				{Name: "Shiraz"},
				{Name: "Chalus"},
				{Name: "Ahwaz"},
			},
		})
		database.Create(&models.Country{
			Name: "USA",
			Cities: []models.City{
				{Name: "New York"},
				{Name: "Washington"},
			},
		})
		database.Create(&models.Country{
			Name: "Germany",
			Cities: []models.City{
				{Name: "Berlin"},
				{Name: "Munich"},
			},
		})
		database.Create(&models.Country{
			Name: "Italy",
			Cities: []models.City{
				{Name: "Roma"},
				{Name: "Turin"},
			},
		})
		database.Create(&models.Country{
			Name: "France",
			Cities: []models.City{
				{Name: "Paris"},
				{Name: "lyon"},
			},
		})

		database.Create(&models.Country{
			Name: "Japan",
			Cities: []models.City{
				{Name: "Tokyo"},
				{Name: "Kyoto"},
			},
		})

		database.Create(&models.Country{
			Name: "South Korea",
			Cities: []models.City{
				{Name: "Seoul"},
				{Name: "Ulsan"},
			},
		})
	}

}

func createPropertyCategory(database *gorm.DB) {
	count := 0
	database.Model(&models.PropertyCategory{}).Select("count(*)").Find(&count)
	if count == 0 {

		database.Create(&models.PropertyCategory{Name: "Body"})
		database.Create(&models.PropertyCategory{Name: "Engine"})
		database.Create(&models.PropertyCategory{Name: "Drivetrain"})
		database.Create(&models.PropertyCategory{Name: "Suspension"})
		database.Create(&models.PropertyCategory{Name: "Equipment"})
		database.Create(&models.PropertyCategory{Name: "Driver support systems"})
		database.Create(&models.PropertyCategory{Name: "Lights"})
		database.Create(&models.PropertyCategory{Name: "Multimedia"})
		database.Create(&models.PropertyCategory{Name: "Safety equipment"})
		database.Create(&models.PropertyCategory{Name: "Seats and steering wheel"})
		database.Create(&models.PropertyCategory{Name: "Windows and mirrors"})
	}

	createProperty(database, "Body")
	createProperty(database, "Engine")
	createProperty(database, "Drivetrain")
	createProperty(database, "Suspension")
	createProperty(database, "Equipment")
	createProperty(database, "Driver support systems")
	createProperty(database, "Lights")
	createProperty(database, "Multimedia")
	createProperty(database, "Safety equipment")
	createProperty(database, "Seats and steering wheel")
	createProperty(database, "Windows and mirrors")
}

func createProperty(database *gorm.DB, cat string) {
	count := 0
	catModel := models.PropertyCategory{}

	database.
		Model(models.PropertyCategory{}).
		Where("name = ?", cat).
		Find(&catModel)

	database.
		Model(&models.Property{}).
		Select(countStarExp).
		Where("category_id = ?", catModel.Id).
		Find(&count)

	if count > 0 || catModel.Id == 0 {
		return
	}
	var props *[]models.Property
	switch cat {
	case "Body":
		props = getBodyProperties(catModel.Id)

	case "Engine":
		props = getEngineProperties(catModel.Id)

	case "Drivetrain":
		props = getDrivetrainProperties(catModel.Id)

	case "Suspension":
		props = getSuspensionProperties(catModel.Id)

	case "Comfort":
		props = getComfortProperties(catModel.Id)

	case "Driver support systems":
		props = getDriverSupportSystemProperties(catModel.Id)

	case "Lights":
		props = getLightsProperties(catModel.Id)

	case "Multimedia":
		props = getMultimediaProperties(catModel.Id)

	case "Safety equipment":
		props = getSafetyEquipmentProperties(catModel.Id)

	case "Seats and steering wheel":
		props = getSeatsProperties(catModel.Id)

	case "Windows and mirrors":
		props = getWindowsProperties(catModel.Id)

	default:
		props = &([]models.Property{})
	}

	for _, prop := range *props {
		database.Create(&prop)
	}
}

func createCarType(database *gorm.DB) {
	count := 0
	database.
		Model(&models.CarType{}).
		Select(countStarExp).
		Find(&count)
	if count == 0 {
		database.Create(&models.CarType{Name: "Crossover"})
		database.Create(&models.CarType{Name: "Sedan"})
		database.Create(&models.CarType{Name: "Sports"})
		database.Create(&models.CarType{Name: "Coupe"})
		database.Create(&models.CarType{Name: "Hatchback"})
	}
}

func createGearbox(database *gorm.DB) {
	count := 0
	database.
		Model(&models.Gearbox{}).
		Select(countStarExp).
		Find(&count)
	if count == 0 {
		database.Create(&models.Gearbox{Name: "Manual"})
		database.Create(&models.Gearbox{Name: "Automatic"})
	}
}

func createColor(database *gorm.DB) {
	count := 0
	database.
		Model(&models.Color{}).
		Select(countStarExp).
		Find(&count)
	if count == 0 {
		database.Create(&models.Color{Name: "Black", HexCode: "#000000"})
		database.Create(&models.Color{Name: "White", HexCode: "#ffffff"})
		database.Create(&models.Color{Name: "Blue", HexCode: "#0000ff"})
	}
}

func createYear(database *gorm.DB) {
	count := 0
	database.
		Model(&models.PersianYear{}).
		Select(countStarExp).
		Find(&count)
	if count == 0 {

		database.Create(&models.PersianYear{
			PersianTitle: "1402",
			Year:         1402,
			StartAt:      time.Date(2023, time.Month(3), 21, 0, 0, 0, 0, time.UTC),
			EndAt:        time.Date(2024, time.Month(3), 20, 0, 0, 0, 0, time.UTC),
		})

		database.Create(&models.PersianYear{
			PersianTitle: "1401",
			Year:         1401,
			StartAt:      time.Date(2022, time.Month(3), 21, 0, 0, 0, 0, time.UTC),
			EndAt:        time.Date(2023, time.Month(3), 21, 0, 0, 0, 0, time.UTC),
		})

		database.Create(&models.PersianYear{
			PersianTitle: "1400",
			Year:         1400,
			StartAt:      time.Date(2021, time.Month(3), 21, 0, 0, 0, 0, time.UTC),
			EndAt:        time.Date(2022, time.Month(3), 21, 0, 0, 0, 0, time.UTC),
		})

		database.Create(&models.PersianYear{
			PersianTitle: "1399",
			Year:         1399,
			StartAt:      time.Date(2020, time.Month(3), 20, 0, 0, 0, 0, time.UTC),
			EndAt:        time.Date(2021, time.Month(3), 21, 0, 0, 0, 0, time.UTC),
		})

		database.Create(&models.PersianYear{
			PersianTitle: "1398",
			Year:         1398,
			StartAt:      time.Date(2019, time.Month(3), 21, 0, 0, 0, 0, time.UTC),
			EndAt:        time.Date(2020, time.Month(3), 20, 0, 0, 0, 0, time.UTC),
		})

		database.Create(&models.PersianYear{
			PersianTitle: "1398",
			Year:         1398,
			StartAt:      time.Date(2018, time.Month(3), 21, 0, 0, 0, 0, time.UTC),
			EndAt:        time.Date(2019, time.Month(3), 21, 0, 0, 0, 0, time.UTC),
		})
	}
}

func Down1() {

}
