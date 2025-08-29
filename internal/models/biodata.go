package models

import "time"

// Animale
type Animal struct {
	ID        string `gorm:"primaryKey" json:"id"`
	Species   string `json:"species"`
	BirthDate string `json:"birth_date"`
}

// Parametri vitali
type VitalSigns struct {
	ID          uint      `gorm:"primaryKey" json:"-"`
	AnimalID    string    `json:"animal_id"`
	HeartRate   int       `json:"heart_rate"`
	SpO2        int       `json:"spo2"`
	Temperature float64   `json:"temperature"`
	Respiration int       `json:"respiration"`
	Timestamp   time.Time `json:"timestamp"`
}

// Stati comportamentali
type ActivityState string

const (
	StateSleeping    ActivityState = "sleeping"
	StateActive      ActivityState = "active"
	StateFeeding     ActivityState = "feeding"
	StateReproducing ActivityState = "reproducing"
)

// Evento comportamentale
type BehaviorEvent struct {
	ID        uint          `gorm:"primaryKey" json:"-"`
	AnimalID  string        `json:"animal_id"`
	State     ActivityState `json:"state"`
	StartTime time.Time     `json:"start_time"`
	EndTime   *time.Time    `json:"end_time,omitempty"`
}

// Payload aggregato per invio
type AnimalData struct {
    Animal        Animal         `json:"animal"`
    VitalSigns    VitalSigns     `json:"vital_signs,omitempty"`
    BehaviorEvent BehaviorEvent  `json:"behavior_event,omitempty"`
}
