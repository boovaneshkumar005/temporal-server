package workflows

import (
	"context"
	"fmt"
	"time"

	"temporal/db"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"
)

// Activities with DB injected
func RegisterPatientActivity(ctx context.Context, d db.Database, name string) (int, error) {
	return d.RegisterPatient(ctx, name)
}

func DoctorConsultationActivity(ctx context.Context, d db.Database, patientID int, notes string) (int, error) {
	return d.DoctorConsultation(ctx, patientID, notes)
}

func GenerateBillActivity(ctx context.Context, d db.Database, patientID int, amount float64) (int, error) {
	return d.GenerateBill(ctx, patientID, amount)
}

// Parallel activities
func LabTest(ctx workflow.Context, patientID int, testName string) (string, error) {
	time.Sleep(2 * time.Second)
	return fmt.Sprintf("Lab '%s' completed for patient %d", testName, patientID), nil
}

func Pharmacy(ctx workflow.Context, patientID int, medicine string) (string, error) {
	time.Sleep(1 * time.Second)
	return fmt.Sprintf("Medicine '%s' provided for patient %d", medicine, patientID), nil
}

// Workflow orchestrating all steps
func HospitalWorkflow(ctx workflow.Context, d db.Database, patientName string) (string, error) {
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: 15 * time.Second,
		RetryPolicy: &temporal.RetryPolicy{
			InitialInterval:    5 * time.Second,
			BackoffCoefficient: 2.0,
			MaximumInterval:    1 * time.Minute,
			MaximumAttempts:    5,
		},
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	cancellationCh := workflow.GetSignalChannel(ctx, "cancel-workflow")
	var cancel bool
	cancellationCh.ReceiveAsync(&cancel)
	if cancel {
		return "", workflow.ErrCanceled
	}

	// Step 1: Register patient
	var patientID int
	if err := workflow.ExecuteActivity(ctx, RegisterPatientActivity, d, patientName).Get(ctx, &patientID); err != nil {
		return "", err
	}

	// Step 2: Consultation
	var consultID int
	if err := workflow.ExecuteActivity(ctx, DoctorConsultationActivity, d, patientID, "Routine checkup").Get(ctx, &consultID); err != nil {
		return "", err
	}

	// Step 3: Parallel activities
	futures := []workflow.Future{
		workflow.ExecuteActivity(ctx, LabTest, patientID, "Blood Test"),
		workflow.ExecuteActivity(ctx, Pharmacy, patientID, "Painkiller"),
	}

	results := make([]string, len(futures))
	for i, f := range futures {
		if err := f.Get(ctx, &results[i]); err != nil {
			return "", err
		}
	}

	// Step 4: Generate bill
	var billID int
	if err := workflow.ExecuteActivity(ctx, GenerateBillActivity, d, patientID, 500.0).Get(ctx, &billID); err != nil {
		return "", err
	}

	return fmt.Sprintf("Patient=%d Consultation=%d Bill=%d Lab=%s Pharmacy=%s",
		patientID, consultID, billID, results[0], results[1]), nil
}
