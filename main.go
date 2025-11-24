package main

import (
	"agnos/internal/config"
	"agnos/internal/modules"
	"agnos/pkg/routers"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := config.ConnectPostgresDB(cfg.PostgresDSN)
	if err != nil {
		log.Fatalf("failed to connect postgres: %v", err)
	}
	defer db.Close()

	schema, err := os.ReadFile("./internal/schemas/schema.sql")
	if err != nil {
		log.Fatalf("failed to read schema.sql: %v", err)
	}

	if _, err := db.Exec(string(schema)); err != nil {
		log.Fatalf("failed to execute schema.sql: %v", err)
	}

	staffModule := modules.NewStaffModule(db, cfg)
	patientModule := modules.NewPatientModule(cfg)

	r := gin.Default()

	routers.StaffRouter(r, staffModule.Handler)
	routers.PatientRouter(r, patientModule.Handler, staffModule.TokenManager)

	r.GET("/healthz", func(ctx *gin.Context) {
		ctx.String(http.StatusOK, "Hello Egnos")
	})

	r.Run(cfg.HttpAddr)
}