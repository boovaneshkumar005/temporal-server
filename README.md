
---

# 🏥 Hospital Management App with Temporal & Go

This project is a **Hospital Management System** built using **Go**, **Temporal**, and **PostgreSQL**.
It demonstrates how **Temporal Workflows** can be used to reliably orchestrate long-running hospital processes such as patient registration, doctor consultation, lab tests, pharmacy, and billing.

---

## 🚀 Features

### Temporal Workflow Concepts Demonstrated

* **Workflow Orchestration**: Coordinates patient registration → doctor consultation → lab tests & pharmacy (parallel) → billing.
* **Activities with Dependency Injection**: Database operations (patient registration, consultations, billing) are injected into workflows as activities.
* **Retry Policies**: Activities automatically retry with exponential backoff on failure (e.g., billing DB error).
* **Parallel Execution**: Lab tests and pharmacy run concurrently to save time.
* **Workflow Cancellation**: Supports cancellation via REST API (using Temporal signals).
* **REST API Integration**: Exposes workflow management through HTTP endpoints for external services.

---

## 🏗 Architecture

```
Go API Layer  --->  Temporal Client  --->  Temporal Server
       |                     |
       v                     v
   PostgreSQL  <--- Activities (DB injected)
```

* **API Layer**: Exposes REST endpoints using Gorilla Mux (`/patients`, `/bills`, `/workflows/cancel`).
* **Temporal Workflow**: Orchestrates patient flow in the hospital.
* **Activities**: Perform real DB operations (Postgres).
* **Signals**: Allow external cancellation of workflows.
* **Retry Policy**: Configurable retries for resilient DB operations.

---

## ⚙️ Workflow Steps

1. **Register Patient** → Stores patient in DB.
2. **Doctor Consultation** → Adds consultation notes to DB.
3. **Parallel Tasks**:

   * **Lab Test** (Blood test)
   * **Pharmacy** (Medicine distribution)
4. **Generate Bill** → Creates a bill entry in DB.
5. **Completion** → Returns all details (patient, consultation, bill, lab, pharmacy).

---

## 📡 REST API Endpoints

### 1. Start Workflow (Register Patient)

```http
POST /patients
{
  "name": "John Doe"
}
```

✅ Starts the hospital workflow for a patient.

---

### 2. Get Patient

```http
GET /patients/{id}
```

✅ Fetch patient details from PostgreSQL.

---

### 3. Get Bill

```http
GET /bills/{id}
```

✅ Fetch billing details from PostgreSQL.

---

### 4. Cancel Workflow

```http
POST /workflows/{workflow_id}/cancel
```

✅ Sends a cancellation signal to Temporal to stop the workflow.

---

## 🛠 Tech Stack

* **Go** – Application logic & API
* **Temporal** – Workflow orchestration
* **PostgreSQL** – Persistent storage
* **Gorilla Mux** – REST API router

---

## 🎯 Why Temporal in this Project?

* Traditional cron jobs / queues **fail silently** → Temporal ensures reliability with retries.
* Hospital workflows are **stateful and long-running** (patients might wait hours/days). Temporal can **pause and resume**.
* **Parallel execution** reduces waiting times (lab & pharmacy).
* **Cancellations** are easy with workflow signals.
* Strong **auditability** – every step is recorded by Temporal.

---

## 🧪 Example Workflow Output

```
Patient=1 Consultation=1 Bill=1 Lab=Lab 'Blood Test' completed for patient 1 Pharmacy=Medicine 'Painkiller' provided for patient 1
```

---

👉 This project is a **hands-on demonstration of Temporal** for orchestrating complex real-world business processes in healthcare.

---

Do you also want me to add a **sequence diagram** (patient request → workflow → activities → DB → response) in the README for interviews?
