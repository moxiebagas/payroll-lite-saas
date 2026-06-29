package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}

	db, err := pgxpool.New(context.Background(), databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(context.Background()); err != nil {
		log.Fatal(err)
	}

	r := chi.NewRouter()

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{
			"status": "ok",
		})
	})

	r.Get("/db-health", func(w http.ResponseWriter, r *http.Request) {
		err := db.Ping(r.Context())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{
				"status": "error",
			})
			return
		}

		writeJSON(w, http.StatusOK, map[string]any{
			"status": "db connected",
		})
	})

	r.Get("/companies/{companyID}/employees", func(w http.ResponseWriter, r *http.Request) {
		companyID := chi.URLParam(r, "companyID")
	
		rows, err := db.Query(r.Context(), `
			SELECT id, employee_number, name, email, basic_salary, status
			FROM employees
			WHERE company_id = $1
			ORDER BY created_at ASC
		`, companyID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{
				"error": err.Error(),
			})
			return
		}
		defer rows.Close()
	
		type Employee struct {
			ID             string  `json:"id"`
			EmployeeNumber string  `json:"employee_number"`
			Name           string  `json:"name"`
			Email          *string `json:"email"`
			BasicSalary    string  `json:"basic_salary"`
			Status         string  `json:"status"`
		}
	
		employees := []Employee{}
	
		for rows.Next() {
			var emp Employee
			err := rows.Scan(
				&emp.ID,
				&emp.EmployeeNumber,
				&emp.Name,
				&emp.Email,
				&emp.BasicSalary,
				&emp.Status,
			)
			if err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{
					"error": err.Error(),
				})
				return
			}
			employees = append(employees, emp)
		}
	
		writeJSON(w, http.StatusOK, employees)
	})

	r.Get("/companies", func(w http.ResponseWriter, r *http.Request) {
		rows, err := db.Query(r.Context(), `
			SELECT id, name
			FROM companies
			ORDER BY created_at ASC
		`)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{
				"error": err.Error(),
			})
			return
		}
		defer rows.Close()
	
		type Company struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		}
	
		companies := []Company{}
	
		for rows.Next() {
			var company Company
			if err := rows.Scan(&company.ID, &company.Name); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]any{
					"error": err.Error(),
				})
				return
			}
			companies = append(companies, company)
		}
	
		writeJSON(w, http.StatusOK, companies)
	})

	r.Post("/companies/{companyID}/payroll-runs", func(w http.ResponseWriter, r *http.Request) {
		companyID := chi.URLParam(r, "companyID")
	
		type Request struct {
			PeriodMonth int `json:"period_month"`
			PeriodYear  int `json:"period_year"`
		}
	
		var req Request
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]any{
				"error": "invalid request body",
			})
			return
		}
	
		tx, err := db.Begin(r.Context())
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{
				"error": err.Error(),
			})
			return
		}
		defer tx.Rollback(r.Context())
	
		var payrollRunID string
	
		err = tx.QueryRow(r.Context(), `
			INSERT INTO payroll_runs (
				company_id,
				period_month,
				period_year,
				status
			)
			VALUES ($1, $2, $3, 'draft')
			RETURNING id
		`, companyID, req.PeriodMonth, req.PeriodYear).Scan(&payrollRunID)
	
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{
				"error": err.Error(),
			})
			return
		}
	
		_, err = tx.Exec(r.Context(), `
			INSERT INTO payroll_details (
				payroll_run_id,
				employee_id,
				basic_salary,
				allowance,
				deduction,
				gross_salary,
				net_salary
			)
			SELECT
				$1,
				id,
				basic_salary,
				0,
				0,
				basic_salary,
				basic_salary
			FROM employees
			WHERE company_id = $2
			AND status = 'active'
		`, payrollRunID, companyID)
	
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{
				"error": err.Error(),
			})
			return
		}
	
		_, err = tx.Exec(r.Context(), `
			UPDATE payroll_runs pr
			SET
				total_employee = x.total_employee,
				total_gross = x.total_gross,
				total_deduction = x.total_deduction,
				total_net = x.total_net,
				updated_at = NOW()
			FROM (
				SELECT
					payroll_run_id,
					COUNT(*) AS total_employee,
					SUM(gross_salary) AS total_gross,
					SUM(deduction) AS total_deduction,
					SUM(net_salary) AS total_net
				FROM payroll_details
				WHERE payroll_run_id = $1
				GROUP BY payroll_run_id
			) x
			WHERE pr.id = x.payroll_run_id
		`, payrollRunID)
	
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{
				"error": err.Error(),
			})
			return
		}
	
		if err := tx.Commit(r.Context()); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]any{
				"error": err.Error(),
			})
			return
		}
	
		writeJSON(w, http.StatusCreated, map[string]any{
			"id": payrollRunID,
		})
	})

	log.Println("API running on port", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}