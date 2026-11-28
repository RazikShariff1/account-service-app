package main

import (
	"os"

	"main/accounts"
	"main/activity"
	"main/h"
	"main/individuals"
	"main/m"
	"main/middleware"
	"main/migrations"
	"main/pgs"
	"main/professions"
	"main/professiontype"
	"main/region"
	"main/road"
	"main/schools"
	"main/secondarydb"
	"main/upload"

	"gofr.dev/pkg/gofr"
)

func main() {
	app := gofr.New()

	app.AddHTTPService("communication-svc", os.Getenv("COMMUNICATION_SVC_BASE_URL"))

	if err := secondarydb.Init(); err != nil {
		app.Logger().Fatalf("failed to connect to secondary db: %v", err)
	}

	if err := secondarydb.Migrate(); err != nil {
		app.Logger().Fatalf("failed to migrate secondary db: %v", err)
	}

	if err := migrations.MigrateIndividualsAddressData(); err != nil {
		app.Logger().Fatalf("failed to migrate individuals address data: %v", err)
	}

	app.Migrate(migrations.All())

	app.UseMiddleware(middleware.Auth())

	m.RegisterRoutes(app)
	h.RegisterRoutes(app)
	accounts.RegisterRoutes(app)
	road.RegisterRoutes(app)
	region.RegisterRoutes(app)
	upload.RegisterRoutes(app)
	schools.RegisterRoutes(app)
	pgs.RegisterRoutes(app)
	professions.RegisterRoutes(app)
	professiontype.RegisterRoutes(app)
	individuals.RegisterRoutes(app)
	activity.RegisterRoutes(app)

	app.Run()
}
