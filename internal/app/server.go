package app

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"

	_ "github.com/lib/pq"
)

type App struct {
	Router *mux.Router
	db     *sql.DB
}

func (a *App) Initialize() {
	// this is an exported function that the main app will use to create a new server
	// Create the router
	router := mux.NewRouter()
  fmt.Println("got a router")

	// create the routes using our handy dandy helper function
	ctx := context.Background()
  // TODO: configure these things a bit better after we get outta the localhost stage
  dbUri := "neo4j://0.0.0.0:7687"
  // TODO: convert these to env variables once i set up proper auth
	dbUser := "neo4j"
	dbPass := "password"
	driver, err := neo4j.NewDriverWithContext(dbUri, neo4j.BasicAuth(dbUser, dbPass, ""))
  if err != nil {
    log.Fatal(err)
  }
  fmt.Println("got initial driver")
	defer driver.Close(ctx)
	err = driver.VerifyConnectivity(ctx)
  fmt.Println("connected to db!")
	if err != nil {
    log.Fatal(err)
		panic("uh oh could not connect to db")
	}
	CreateRoutes(router, ctx, driver)

	// return the router
	a.Router = router

}

func (a *App) Run() {
	log.Fatal(http.ListenAndServe(":8080", a.Router))
}
