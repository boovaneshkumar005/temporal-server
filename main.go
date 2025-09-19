package main

import (
	"fmt"
	"log"
	"net/http"

	"temporal/api"
	"temporal/db"
	workflows "temporal/workflow"

	"github.com/gorilla/mux"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

func main() {
	// DB
	pg, err := db.NewPostgresDB()
	if err != nil {
		log.Fatal(err)
	}

	// Temporal client
	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()

	// Worker
	wrk := worker.New(c, "HOSPITAL_TASK_QUEUE", worker.Options{})
	wrk.RegisterWorkflow(workflows.HospitalWorkflow)
	wrk.RegisterActivity(workflows.RegisterPatientActivity)
	wrk.RegisterActivity(workflows.DoctorConsultationActivity)
	wrk.RegisterActivity(workflows.GenerateBillActivity)
	wrk.RegisterActivity(workflows.LabTest)
	wrk.RegisterActivity(workflows.Pharmacy)

	go func() {
		if err := wrk.Run(worker.InterruptCh()); err != nil {
			log.Fatal(err)
		}
	}()

	// API
	r := mux.NewRouter()
	api.SetupRoutes(r, c, pg)

	fmt.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
