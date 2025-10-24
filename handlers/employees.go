// handlers/employees.go
package handlers

import (
    "context"
    "net/http"
    "yourproject/models"
    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/jackc/pgx/v5"
)

// GET /api/employees
func GetEmployees(db *pgxpool.Pool) gin.HandlerFunc {
    return func(c *gin.Context) {
        ctx := context.Background()
        rows, err := db.Query(ctx, `
            SELECT id, employee_id, first_name, last_name, civil_id, civil_id_expiry,
                   passport_number, passport_expiry, nationality, joining_date, designation,
                   department, project_id, basic_salary, housing_allowance, transport_allowance,
                   other_allowances, food_allowance_per_day, annual_leave_entitlement, status, created_at
            FROM employees ORDER BY created_at DESC`)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
            return
        }
        defer rows.Close()

        var employees []models.Employee
        for rows.Next() {
            var e models.Employee
            var projectIDNull pgx.NullInt64
            err = rows.Scan(
                &e.ID, &e.EmployeeID, &e.FirstName, &e.LastName, &e.CivilID, &e.CivilIDExpiry,
                &e.PassportNumber, &e.PassportExpiry, &e.Nationality, &e.JoiningDate, &e.Designation,
                &e.Department, &projectIDNull, &e.BasicSalary, &e.HousingAllowance,
                &e.TransportAllowance, &e.OtherAllowances, &e.FoodAllowancePerDay,
                &e.AnnualLeaveEntitlement, &e.Status, &e.CreatedAt)
            if err != nil {
                c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
                return
            }
            if projectIDNull.Valid {
                p := projectIDNull.Int64
                e.ProjectID = &p
            }
            employees = append(employees, e)
        }
        c.JSON(http.StatusOK, employees)
    }
}

// POST /api/employees
func CreateEmployee(db *pgxpool.Pool) gin.HandlerFunc {
    return func(c *gin.Context) {
        var emp models.Employee
        if err := c.BindJSON(&emp); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
            return
        }
        ctx := context.Background()
        // Insert with SQL or pgx.NamedExec, return created employee with ID
        // Example insert omitted for brevity

        c.JSON(http.StatusCreated, emp)  // Respond with created employee
    }
}
