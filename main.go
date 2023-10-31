package main

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"errors"

	"strconv"
)

/*
   DATA
*/

type car struct {
	ID              int    `json:"id"`
	Name            string `json:"name"`
	FirmwareVersion string `json:"firmware_version"`
}

var cars = []car{
	{ID: 1, Name: "Racing Car", FirmwareVersion: "v1.5.7"},
	{ID: 2, Name: "Family Car", FirmwareVersion: "v1.2.1"},
	{ID: 3, Name: "Terrain Car", FirmwareVersion: "v0.9.5"},
}

/*
	CONTROLLERS
*/

func getCars(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, cars)
}

func getCarById(c *gin.Context) {
	str_id := c.Param("id")
	id, err := strconv.Atoi(str_id)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Incorrect id."})
		return
	}
	car, err := findCarById(id)
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Car not found."})
		return
	}
	c.IndentedJSON(http.StatusOK, car)
}

func createCar(c *gin.Context) {
	var newCar car
	if err := c.BindJSON(&newCar); err != nil {
		return
	}
	cars = append(cars, newCar)
	c.IndentedJSON(http.StatusCreated, newCar)
}

func updateCar(c *gin.Context) {
	str_id, ok := c.GetQuery("id")
	if !ok {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Missing id query parameter."})
		return
	}
	id, err := strconv.Atoi(str_id)
	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Incorrect id."})
		return
	}
	car, err := findCarById(id)
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "Car not found."})
		return
	}
	version, ok := c.GetQuery("firmware_version")
	if !ok {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Missing firmware_version query parameter."})
		return
	}
	car.FirmwareVersion = version
	c.IndentedJSON(http.StatusOK, car)
}

/*
	UTILS
*/

func findCarById(id int) (*car, error) {
	for i, c := range cars {
		if c.ID == id {
			return &cars[i], nil
		}
	}
	return nil, errors.New("car not found")
}

/*
	MAIN
*/

func main() {
	router := gin.Default()
	router.GET("/cars", getCars)        //	curl "localhost:8080/cars"
	router.GET("/cars/:id", getCarById) //	curl "localhost:8080/cars/1"
	router.POST("/cars", createCar)     //	curl "localhost:8080/cars" --header "Content-Type: application/json" -d @new_car.json --request "POST"
	router.PATCH("/update", updateCar)  //	curl "localhost:8080/update?id=4&firmware_version=v3.0.0" --request "PATCH"
	router.Run("localhost:8080")
}
