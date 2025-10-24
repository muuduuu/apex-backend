// models/employee.go
package models

import (
    "time"
    "github.com/shopspring/decimal"
)

type Employee struct {
    ID                  int64           `json:"id"`
    EmployeeID          string          `json:"employeeId"`
    FirstName           string          `json:"firstName"`
    LastName            string          `json:"lastName"`
    CivilID             string          `json:"civilId"`
    CivilIDExpiry       time.Time       `json:"civilIdExpiry"`
    PassportNumber      string          `json:"passportNumber"`
    PassportExpiry      time.Time       `json:"passportExpiry"`
    Nationality         string          `json:"nationality"`
    JoiningDate         time.Time       `json:"joiningDate"`
    Designation         string          `json:"designation"`
    Department          string          `json:"department"`
    ProjectID           *int64          `json:"projectId,omitempty"`
    BasicSalary         decimal.Decimal `json:"basicSalary"`
    HousingAllowance    decimal.Decimal `json:"housingAllowance"`
    TransportAllowance  decimal.Decimal `json:"transportAllowance"`
    OtherAllowances     decimal.Decimal `json:"otherAllowances"`
    FoodAllowancePerDay decimal.Decimal `json:"foodAllowancePerDay"`
    AnnualLeaveEntitlement int          `json:"annualLeaveEntitlement"`
    Status              string          `json:"status"` // active, absconded, resigned, terminated
    CreatedAt           time.Time       `json:"createdAt"`
}
