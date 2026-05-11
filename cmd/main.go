package main

import (
	"net/http"
	"github.com/labstack/echo/v4"
)

// Definition de la structure d'u etudiant

type Etudiant struct{
	Nom string `json:"nom"`
	Prenom string `json:"prenom"`
	INE  string `json:"ine"`
}
func main(){

	e:=echo.New()

	e.GET("/listes",func( c echo.Context) error{

	etudiants:=[]Etudiant{
			{	Nom: "GNISSIEN",
				Prenom:"Migouel",
				INE: "E04074620191",
			},
			{	Nom: "KABORE",
				Prenom:"Balias",
				INE: "N3474620191",
			},
		}

		return c.JSON(http.StatusOK,etudiants)

	})


	e.Logger.Fatal(e.Start(":8000"))


}








// package main
 
// import (
// 	"database/sql"
// 	"log"

// 	"go_learning_echo_gokit/internal/endpoint"
// 	"go_learning_echo_gokit/internal/repository"
// 	"go_learning_echo_gokit/internal/transport"
// 	"go_learning_echo_gokit/internal/services"

// 	"github.com/labstack/echo/v4"
// 	"github.com/labstack/echo/v4/middleware"
// 	_ "github.com/mattn/go-sqlite3"
// )

// func main() {
// 	db, err := sql.Open("sqlite3", "./app.db")
// 	if err != nil {
// 		log.Fatalf("Erreur SQL: %v", err)
// 	}
// 	defer db.Close()

// 	schema := `
// 	CREATE TABLE IF NOT EXISTS eleve (
// 		id TEXT PRIMARY KEY DEFAULT (lower(hex(randomblob(16)))),
// 		first_name TEXT NOT NULL,
// 		last_name TEXT NOT NULL,
// 		age INTEGER NOT NULL,
// 		ville TEXT NOT NULL,
// 		parent_contact TEXT NOT NULL
// 	);`
	
// 	if _, err := db.Exec(schema); err != nil {
// 		log.Fatalf("Erreur Schéma: %v", err)
// 	}

// 	queries := repository.New(db)
// 	svc := services.NewService(queries)
// 	eps := endpoint.MakeEndpoints(svc)

// 	e := echo.New()

// 	e.Use(middleware.Logger())
// 	e.Use(middleware.Recover())
// 	e.Use(middleware.CORS())

// 	transport.NewHTTPHandler(e, eps)

// 	port := "8000"
// 	log.Printf("Projet go_learning_echo_gokit lancé sur http://localhost:%s", port)
// 	if err := e.Start(":" + port); err != nil {
// 		log.Fatal(err)
// 	}
// }


