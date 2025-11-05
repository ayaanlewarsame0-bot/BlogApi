package database

import (
	"blogAPI/models"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)



var Db *gorm.DB// used to call db into anthoer function

func InitDB() {
	// open the database
	connStr := "user=postgres host=localhost password=Catarinax7 dbname=blog  sslmode=disable"

	var err error// used to call outside of function along with var Db*gorm
	Db, err = gorm.Open(postgres.Open(connStr), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	// migrate the tables(object)
	err = Db.AutoMigrate(&models.User{}, &models.Post{})// migrate using struct model and the struct name
	if err != nil {
		log.Fatal("error migrating table", err)
	}
}
