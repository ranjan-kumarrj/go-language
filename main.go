package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

type Employee struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}

var employees = []Employee{
	{ID: 1, Name: "Ranjith", Email: "ranjith@example.com", Role: "Developer"},
	{ID: 2, Name: "Arun", Email: "arun@example.com", Role: "Team Lead"},
	{ID: 3, Name: "Kumar", Email: "kumar@example.com", Role: "Tester"},
}

// Home API
func homeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Welcome to Go Employee API!")
}

// Get all employees / Create employee
func employeesHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	if r.Method == http.MethodGet {
		json.NewEncoder(w).Encode(employees)
		return
	}

	if r.Method == http.MethodPost {
		var employee Employee

		err := json.NewDecoder(r.Body).Decode(&employee)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if employee.Name == "" || employee.Email == "" {
			http.Error(w, "Name and email are required", http.StatusBadRequest)
			return
		}

		employee.ID = len(employees) + 1
		employees = append(employees, employee)

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(employee)
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

// Get employee by ID
func employeeDetailHandler(w http.ResponseWriter, r *http.Request) {

	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idString := strings.TrimPrefix(r.URL.Path, "/api/employees/")

	id, err := strconv.Atoi(idString)
	if err != nil {
		http.Error(w, "Invalid employee ID", http.StatusBadRequest)
		return
	}

	for _, employee := range employees {
		if employee.ID == id {
			json.NewEncoder(w).Encode(employee)
			return
		}
	}

	http.Error(w, "Employee not found", http.StatusNotFound)
}

// Get employee statistics
func employeeStatsHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	developers := 0
	teamLeads := 0
	testers := 0

	for _, employee := range employees {
		switch employee.Role {
		case "Developer":
			developers++
		case "Team Lead":
			teamLeads++
		case "Tester":
			testers++
		}
	}

	stats := map[string]int{
		"total_employees": len(employees),
		"developers":      developers,
		"team_leads":      teamLeads,
		"testers":         testers,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

func main() {

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/employees", employeesHandler)
	http.HandleFunc("/api/employees/stats", employeeStatsHandler)
	http.HandleFunc("/api/employees/", employeeDetailHandler)

	fmt.Println("Employee API running on port 8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Server error:", err)
	}
}
