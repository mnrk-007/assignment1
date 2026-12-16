package company

import (
	"fmt"
	"io"
)

type Employee interface{ GetDetails() string }

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time | ID: %d | Name: %s | Monthly salary: %.2f", e.ID, e.Name, e.MonthlySalary)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time | ID: %d | Name: %s | Hourly rate: %.2f | Hours worked: %.2f | Pay: %.2f", e.ID, e.Name, e.HourlyRate, e.HoursWorked, e.HourlyRate*e.HoursWorked)
}

type Company struct{ employees map[uint64]Employee }

func NewCompany() *Company { return &Company{employees: make(map[uint64]Employee)} }
func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	if e == nil {
		return fmt.Errorf("employee cannot be nil")
	}
	c.employees[id] = e
	return nil
}
func (c *Company) ListEmployees(out io.Writer) {
	if len(c.employees) == 0 {
		fmt.Fprintln(out, "No employees.")
		return
	}
	// Sorting IDs makes the output predictable between runs.
	ids := make([]uint64, 0, len(c.employees))
	for id := range c.employees {
		ids = append(ids, id)
	}
	for i := 0; i < len(ids); i++ {
		for j := i + 1; j < len(ids); j++ {
			if ids[j] < ids[i] {
				ids[i], ids[j] = ids[j], ids[i]
			}
		}
	}
	for _, id := range ids {
		fmt.Fprintln(out, c.employees[id].GetDetails())
	}
}
func Run(out io.Writer) {
	c := NewCompany()
	_ = c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Aruzhan", MonthlySalary: 350000})
	_ = c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Dias", HourlyRate: 2500, HoursWorked: 40})
	fmt.Fprintln(out, "=== Company employees ===")
	c.ListEmployees(out)
}
