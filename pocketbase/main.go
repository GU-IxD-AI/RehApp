package main

import (
	"log"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/plugins/migratecmd"
	_ "github.com/GU-IxD-AI/RehApp/pocketbase/migrations"
)

func main() {
	app := pocketbase.New()
	migratecmd.MustRegister(app, app.RootCmd, migratecmd.Config{})
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
