package api

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"temporal/db"
	workflows "temporal/workflow"

	"github.com/gorilla/mux"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/workflow"
)

type PatientRequest struct {
	Name string `json:"name"`
}

// POST /patients - start workflow
func CreatePatientHandler(c client.Client, d db.Database) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req PatientRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		options := client.StartWorkflowOptions{
			ID:        "hospital_" + time.Now().Format("20060102150405"),
			TaskQueue: "HOSPITAL_TASK_QUEUE",
		}

		we, err := c.ExecuteWorkflow(context.Background(), options, func(ctx workflow.Context, name string) (string, error) {
			return workflows.HospitalWorkflow(ctx, d, name)
		}, req.Name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		json.NewEncoder(w).Encode(map[string]string{
			"workflow_id": we.GetID(),
			"run_id":      we.GetRunID(),
		})
	}
}

// GET /patients/{id} - patient details
func GetPatientHandler(d db.Database) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := mux.Vars(r)["id"]
		row := d.(*db.PostgresDB).Conn().QueryRow("SELECT id, name, registered_at FROM patients WHERE id=$1", id)

		var pid int
		var name string
		var registeredAt time.Time
		if err := row.Scan(&pid, &name, &registeredAt); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":            pid,
			"name":          name,
			"registered_at": registeredAt,
		})
	}
}

// GET /bills/{id} - bill details
func GetBillHandler(d db.Database) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := mux.Vars(r)["id"]
		row := d.(*db.PostgresDB).Conn().QueryRow("SELECT id, patient_id, amount, billed_at FROM bills WHERE id=$1", id)

		var bid, pid int
		var amount float64
		var billedAt time.Time
		if err := row.Scan(&bid, &pid, &amount, &billedAt); err != nil {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}

		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":         bid,
			"patient_id": pid,
			"amount":     amount,
			"billed_at":  billedAt,
		})
	}
}

// POST /workflows/{workflow_id}/cancel - cancel workflow
func CancelWorkflowHandler(c client.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		workflowID := mux.Vars(r)["workflow_id"]
		err := c.SignalWorkflow(context.Background(), workflowID, "", "cancel-workflow", true)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Write([]byte("Workflow cancellation signal sent"))
	}
}

// Setup all routes
func SetupRoutes(r *mux.Router, c client.Client, d db.Database) {
	r.HandleFunc("/patients", CreatePatientHandler(c, d)).Methods("POST")
	r.HandleFunc("/patients/{id}", GetPatientHandler(d)).Methods("GET")
	r.HandleFunc("/bills/{id}", GetBillHandler(d)).Methods("GET")
	r.HandleFunc("/workflows/{workflow_id}/cancel", CancelWorkflowHandler(c)).Methods("POST")
}
