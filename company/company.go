package company

import "fmt"

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full-time: ID %d, %s, monthly salary %.2f", e.ID, e.Name, e.MonthlySalary)
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part-time: ID %d, %s, rate %.2f x %.1f hours = %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked, e.HourlyRate*e.HoursWorked)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}

func RunCompany() {
	c := NewCompany()
	fmt.Println("=== Company ===")
	if err := c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Aigerim", MonthlySalary: 2500}); err != nil {
		fmt.Println("Error:", err)
	}
	if err := c.AddEmployee(2, PartTimeEmployee{ID: 2, Name: "Daniyar", HourlyRate: 12.5, HoursWorked: 80}); err != nil {
		fmt.Println("Error:", err)
	}
	if err := c.AddEmployee(1, FullTimeEmployee{ID: 1, Name: "Duplicate", MonthlySalary: 1}); err != nil {
		fmt.Println("Error:", err)
	}
	c.ListEmployees()
}
