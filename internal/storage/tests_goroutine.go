package storage

import (
	"sync"
	"testing"
	"time"

	"github.com/M-ballabio1/go_rest_biomed_tracking/internal/models"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// Setup DB in-memory per test
func setupTestDB(t *testing.T) {
	var err error
	DB, err = gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to open in-memory DB: %v", err)
	}
	if err := DB.AutoMigrate(&models.Animal{}, &models.VitalSigns{}, &models.BehaviorEvent{}); err != nil {
		t.Fatalf("Failed to migrate: %v", err)
	}
}

func TestConcurrentVitalSignsInsertion(t *testing.T) {
	setupTestDB(t)

	// Creo un animale di test
	animal := &models.Animal{ID: "A001", Species: "rat", BirthDate: "2023-01-01"}
	if err := SaveAnimal(animal); err != nil {
		t.Fatalf("Failed to save animal: %v", err)
	}

	var wg sync.WaitGroup
	numRoutines := 5
	wg.Add(numRoutines)

	// Canale per raccogliere errori
	errCh := make(chan error, numRoutines)

	// Lancia più goroutine per inserire vital signs
	for i := 0; i < numRoutines; i++ {
		go func(idx int) {
			defer wg.Done()
			v := &models.VitalSigns{
				AnimalID:    animal.ID,
				HeartRate:   60 + idx,
				SpO2:        95 + idx,
				Temperature: 36.5 + float64(idx),
				Respiration: 20 + idx,
				Timestamp:   time.Now(),
			}
			err := SaveVitalSigns(v)
			errCh <- err
		}(i)
	}

	wg.Wait()
	close(errCh)

	for err := range errCh {
		if err != nil {
			t.Errorf("Error inserting vital signs: %v", err)
		}
	}

	// Verifica quante righe sono state inserite
	var count int64
	if err := DB.Model(&models.VitalSigns{}).Where("animal_id = ?", animal.ID).Count(&count).Error; err != nil {
		t.Fatalf("Failed to count vital signs: %v", err)
	}
	if count != int64(numRoutines) {
		t.Errorf("Expected %d entries, got %d", numRoutines, count)
	}
}
