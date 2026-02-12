package scheduling

type EmployeeQueue interface {
	Next() Employee
	Size() int
}

type employeeQueue struct {
	employees []Employee
	queue     Queue
}

func (eq *employeeQueue) Size() int {
	return len(eq.employees)
}

func (eq *employeeQueue) Next() Employee {
	i := eq.queue.Next()

	return eq.employees[i]
}

func NewEmployeeQueue(employees []Employee) EmployeeQueue {
	return &employeeQueue{
		employees: employees,
		queue:     NewQueue(len(employees)),
	}

}
