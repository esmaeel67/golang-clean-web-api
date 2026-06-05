package migrations

import (
	"github.com/esmaeel67/golang-clean-web-api/config"
	"github.com/esmaeel67/golang-clean-web-api/constants"
	"github.com/esmaeel67/golang-clean-web-api/data/db"
	"github.com/esmaeel67/golang-clean-web-api/data/models"
	"github.com/esmaeel67/golang-clean-web-api/pkg/logging"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var logger = logging.NewLogger(config.GetConfig())

func Up1() {
	database := db.GetDB()
	createTables(database)
	createDefaultInformation(database)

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

func createDefaultInformation(database *gorm.DB) {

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

	createCountry(database)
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
func Down1() {

}
