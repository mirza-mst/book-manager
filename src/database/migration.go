package database

import "bookmanagement/src/model"


func Migrate(){
	err := DB.AutoMigrate(&model.User{}, &model.Otp{}, &model.Efficacy{})
	DB.Migrator().DropColumn(&model.User{}, "email")
	DB.Migrator().DropColumn(&model.User{}, "password")

	if err != nil {
		panic(err)
	}
}