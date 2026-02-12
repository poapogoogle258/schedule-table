package scheduling

import (
	"errors"
	"schedule_table/internal/model/dao"
	"schedule_table/util"
	"time"

	"github.com/google/uuid"
)

type Employee interface {
	GetId() uuid.UUID
	GetDate() *dao.Employee
	GetTimeline() ITimeLine

	AddShift(task *dao.Task) error
	RemoveShift(task *dao.Task)
	AddLeave(leave *dao.Leave) error
	RemoveLeave(leaveId uuid.UUID)
	IsFree(start, end time.Time) bool
	HasShift(taskId uuid.UUID) bool
}

type employee struct {
	id       uuid.UUID
	data     *dao.Employee
	timeline ITimeLine
}

func (e *employee) GetId() uuid.UUID {
	return e.id
}

func (e *employee) GetDate() *dao.Employee {
	return e.data
}

func (e *employee) GetTimeline() ITimeLine {
	return e.timeline
}

var ErrShiftOverlapping = errors.New("shift overlapping")
var ErrRestOverlapping = errors.New("rest overlapping")

func (e *employee) AddShift(task *dao.Task) error {

	shift := NewWork(task.Id, nil, task.Start, task.End, task.Description.Priority, Works)
	e.timeline.AddWork(shift)

	if task.Description.BreakTime > 0 {
		rest := NewWork(uuid.New(), &task.Id, task.End, task.End.Add(time.Minute*time.Duration(task.Description.BreakTime)), task.Description.Priority, Rest)
		e.timeline.AddWork(rest)
	}

	// write task.person description
	task.OriginalEmployeeId = &e.id
	task.EmployeeId = &e.id
	task.Person = e.data

	return nil

}

func (e *employee) RemoveShift(task *dao.Task) {

	e.timeline.RemoveWork(task.Id)

	// remove task.person description
	task.OriginalEmployeeId = nil
	task.EmployeeId = nil
	task.Person = nil

}

func (e *employee) AddLeave(leave *dao.Leave) error {

	leaveWork := NewWork(leave.Id, nil, leave.Date, leave.Date, 0, Leave)
	e.timeline.AddWork(leaveWork)

	return nil

}

func (e *employee) RemoveLeave(leaveId uuid.UUID) {

	e.timeline.RemoveWork(leaveId)
}

func (e *employee) HasShift(shiftId uuid.UUID) bool {

	for _, word := range e.timeline.GetWorks() {
		if word.Id == shiftId {
			return true
		}
	}
	return false
}

func (e *employee) IsFree(start, end time.Time) bool {
	for _, work := range e.timeline.GetWorks() {
		if util.IsOverlapping(work.Start, work.End, start, end) {
			return false
		}
	}

	return true

}

func NewEmployee(data *dao.Employee) Employee {
	return &employee{
		id:       data.Id,
		data:     data,
		timeline: NewTimeLine(),
	}
}
