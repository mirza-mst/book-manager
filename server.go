package main

import (
	"bookmanagement/src"
	"log"
)


func main ()  {
	log.Println("START")
	app := src.SetupApp()
	log.Println("SETUP DONE")


	log.Println("server started on port 3000")
	log.Fatal(app.Listen(":3000"))

}

