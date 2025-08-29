package api

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/M-ballabio1/go_rest_biomed_tracking/internal/models"
	"github.com/M-ballabio1/go_rest_biomed_tracking/internal/storage"
)



func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Root info
	r.GET("/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"api":         "Go Animal Biomedical Sensing API",
			"description": "Gestisce animali, parametri vitali e comportamenti",
			"endpoints": []string{
				"POST /animals",
				"GET /animals/:id",
				"POST /vitals",
				"GET /vitals/:id/latest",
				"POST /behavior",
				"GET /behavior/:id",
			},
		})
	})

	// Animale
	r.POST("/animals", func(c *gin.Context) {
		var a models.Animal
		if err := c.BindJSON(&a); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := storage.SaveAnimal(&a); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, a)
	})

	r.GET("/animals/:id", func(c *gin.Context) {
		id := c.Param("id")
		animal, err := storage.GetAnimalByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "Animal not found"})
			return
		}
		c.JSON(http.StatusOK, animal)
	})

	// Vital signs
	r.POST("/vitals", func(c *gin.Context) {
		var v models.VitalSigns
		if err := c.BindJSON(&v); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		v.Timestamp = time.Now()
		if err := storage.SaveVitalSigns(&v); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, v)
	})

	r.GET("/vitals/:id/latest", func(c *gin.Context) {
		id := c.Param("id")
		v, err := storage.GetLatestVital(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "No vital signs found"})
			return
		}
		c.JSON(http.StatusOK, v)
	})

	// Behavior
	r.POST("/behavior", func(c *gin.Context) {
		var b models.BehaviorEvent
		if err := c.BindJSON(&b); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		if err := storage.SaveBehavior(&b); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusCreated, b)
	})

	r.GET("/behavior/:id", func(c *gin.Context) {
		id := c.Param("id")
		events, err := storage.GetBehaviorHistory(id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, events)
	})

	return r
}
