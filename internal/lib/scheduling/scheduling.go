package scheduling

import (
	"errors"
	"fmt"
	"schedule_table/internal/constant"
	"schedule_table/internal/model/dao"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotHaveEmployeeAvailable = errors.New("not have employee available")
	ErrNotFountEmployee         = errors.New("not fount employee(ot)")
	ErrIsBusy                   = errors.New("is busy")
)

type Scheduling interface {
	Commit(schedule *dao.Schedule, task *dao.Task) error
}

type scheduling struct {
	id       uuid.UUID
	queue    EmployeeQueue
	employee []Employee
}

type timeRange struct {
	Start time.Time
	End   time.Time
}

func (sh scheduling) Commit(schedule *dao.Schedule, task *dao.Task) error {

	workRange := &timeRange{task.Start, task.End}
	restRange := &timeRange{task.End, task.End.Add(time.Duration(schedule.BreakTime) * time.Minute)}
	shiftRange := &timeRange{workRange.Start, restRange.End}

	if task.Status == constant.TaskGenerated || task.Status == constant.TaskCreated {
		for range sh.queue.Size() {
			employee := sh.queue.Next()
			if employee.IsFree(shiftRange.Start, shiftRange.End) {
				// commit task here
				if err := employee.AddShift(task); err == nil {
					return nil
				} else {
					return fmt.Errorf("commitScheduling_employee[%s]: %w", employee.GetId(), err)
				}
			}
		}

		return ErrNotHaveEmployeeAvailable

	} else if task.Status == constant.TaskOvertime {
		for i := range sh.employee {
			if task.OriginalEmployeeId != nil && sh.employee[i].GetId() == *task.OriginalEmployeeId {
				// force add task to employee here
				if err := sh.employee[i].AddShift(task); err != nil {
					return nil
				} else {
					return fmt.Errorf("commitScheduling_employee[%s]: %w", sh.employee[i].GetId(), err)

				}
			}
		}

		return ErrNotFountEmployee

	} else if task.Status == constant.TaskCanceled {
		// pass
		return nil
	} else {
		// pass
		return nil
	}

}

func NewScheduling(scheduleId uuid.UUID, employeeQueueOrdered []Employee) Scheduling {

	return &scheduling{
		id:       scheduleId,
		employee: employeeQueueOrdered,
		queue:    NewEmployeeQueue(employeeQueueOrdered),
	}
}
