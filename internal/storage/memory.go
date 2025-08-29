package storage

import (
	"github.com/M-ballabio1/go_rest_biomed_tracking/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB(path string) error {
	var err error
	DB, err = gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		return err
	}

	return DB.AutoMigrate(&models.Animal{}, &models.VitalSigns{}, &models.BehaviorEvent{})
}

// CRUD esempio

func SaveAnimal(a *models.Animal) error {
	return DB.Create(a).Error
}

func GetAnimalByID(id string) (*models.Animal, error) {
	var a models.Animal
	err := DB.First(&a, "id = ?", id).Error
	return &a, err
}

func SaveVitalSigns(v *models.VitalSigns) error {
	return DB.Create(v).Error
}

func GetLatestVital(animalID string) (*models.VitalSigns, error) {
	var v models.VitalSigns
	err := DB.Where("animal_id = ?", animalID).Order("timestamp desc").First(&v).Error
	return &v, err
}

func SaveBehavior(b *models.BehaviorEvent) error {
	return DB.Create(b).Error
}

func GetBehaviorHistory(animalID string) ([]models.BehaviorEvent, error) {
	var events []models.BehaviorEvent
	err := DB.Where("animal_id = ?", animalID).Order("start_time desc").Find(&events).Error
	return events, err
}