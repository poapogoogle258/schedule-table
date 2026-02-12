package service

import (
	"fmt"
	"schedule_table/internal/lib/scheduling"
	"schedule_table/internal/model/dao"
	"schedule_table/internal/model/dto"
	"schedule_table/internal/pkg/logger"
	"schedule_table/internal/repository"
	"schedule_table/util"
	"time"

	"github.com/google/uuid"
	"github.com/jinzhu/copier"
)

type TaskService interface {
	GetTasksOfCalendars(calendarId string, start time.Time, end time.Time) ([]*dto.TaskInfo, error)
	UpdateTask(taskId string, data *dto.TaskRequest) (*dto.TaskInfo, error)
	RefreshTasksOfCalendar(calendar *dao.Calendar, start time.Time, end time.Time) error
	IsExist(calendarId string, taskId string) bool
}

type taskService struct {
	taskRepo    repository.TaskRepository
	transaction repository.Transaction
}

func (s *taskService) IsExist(calendarId string, taskId string) bool {
	return s.taskRepo.IsExist("id = ? AND calendar_id = ?", taskId, calendarId)
}

func (s *taskService) GetTasksOfCalendars(calendarId string, start time.Time, end time.Time) ([]*dto.TaskInfo, error) {

	tasks, err := s.taskRepo.FindManyWithJoin("tasks.calendar_id = ? AND tasks.start BETWEEN ? AND ?", calendarId, start, end)
	if err != nil {
		return nil, err
	}

	result := []*dto.TaskInfo{}
	copier.Copy(&result, tasks)

	return result, nil

}

func NewMapEmployee(employees []*dao.Employee) map[uuid.UUID]scheduling.Employee {
	mapEmployee := make(map[uuid.UUID]scheduling.Employee)
	for i := range employees {
		mapEmployee[employees[i].Id] = scheduling.NewEmployee(employees[i])
	}

	return mapEmployee
}

func (s *taskService) RefreshTasksOfCalendar(calendar *dao.Calendar, start time.Time, end time.Time) error {

	mapEmployee := NewMapEmployee(calendar.Employees)
	// load leave_day to employees
	for _, leave := range calendar.Leaves {
		if leave.Status == dao.Accept {
			if _, ok := mapEmployee[leave.EmployeeId]; ok {
				mapEmployee[leave.EmployeeId].AddLeave(leave)
			}
		}
	}

	// init scheduleManage queue
	schedulingMaster := make(map[uuid.UUID]scheduling.Scheduling)
	mapSchedule := make(map[uuid.UUID]*dao.Schedule)
	for _, schedule := range calendar.Schedules {
		mapSchedule[schedule.Id] = schedule
		if schedule.MasterScheduleId == schedule.Id { // is MasterSchedule
			orderQueue := OrderQueueEmployee(mapEmployee, schedule.EmployeeQueue)
			schedulingMaster[schedule.Id] = scheduling.NewScheduling(schedule.Id, orderQueue)
		}
	}

	// init generate task from schedule config
	fmt.Printf("calendar_id = %s AND extra = false AND start BETWEEN %s AND %s", calendar.Id.String(), start, end)
	tasksCreated := util.Must(s.taskRepo.FindMany("calendar_id = ? AND extra = false AND start BETWEEN ? AND ?", calendar.Id.String(), start, end))

	tasks := make([]*dao.Task, 0)
	for _, schedule := range calendar.Schedules {
		tasksGenerate := scheduling.CreateRecurrenceTasks(schedule, start, end)
		tasks = append(tasks, tasksGenerate...)
	}

	// init task before commit employee to task
	OverrideTasks(tasks, tasksCreated)
	scheduling.OrderTasks(tasks)

	for i := range tasks {
		scheduleMasterId := mapSchedule[tasks[i].ScheduleId].MasterScheduleId
		schedulingMaster[scheduleMasterId].Commit(mapSchedule[tasks[i].ScheduleId], tasks[i])
	}

	// Refresh Tasks
	db := s.transaction.Begin()
	defer db.Rollback()

	taskRepo := s.taskRepo.InjectionTx(db)

	tasksExcept := ExpectTasks(tasks, tasksCreated)
	tasksIdDelete := make([]string, len(tasksExcept))
	for i := range tasksExcept {
		tasksIdDelete[i] = tasksExcept[i].Id.String()
	}
	if len(tasksIdDelete) > 0 {
		if err := taskRepo.Delete("id IN ?", tasksIdDelete); err != nil {
			return err
		}
	}

	if err := taskRepo.Upsert(tasks); err != nil {
		return err
	}

	db.Commit()
	return nil

}

func (s *taskService) UpdateTask(taskId string, data *dto.TaskRequest) (*dto.TaskInfo, error) {

	insert := util.Must(s.taskRepo.FindOne("id = ?", taskId))
	insert.Start = data.Start
	insert.End = data.End
	insert.Status = data.Status
	insert.EmployeeId = nil
	if data.Person != nil {
		insert.EmployeeId = &data.Person.Id
	}

	if err := s.taskRepo.Save(insert); err != nil {
		return nil, err
	}

	task := util.Must(s.taskRepo.FindOneWithJoin("id = ?", taskId))
	result := &dto.TaskInfo{}
	copier.Copy(result, task)

	return result, nil

}

func NewTaskService(taskRepo repository.TaskRepository, transaction repository.Transaction) TaskService {
	return &taskService{
		taskRepo:    taskRepo,
		transaction: transaction,
	}
}

func OrderQueueEmployee(mapEmployee map[uuid.UUID]scheduling.Employee, queue []*dao.EmployeeQueue) []scheduling.Employee {
	result := make([]scheduling.Employee, len(queue))
	for i := range queue {
		if _, ok := mapEmployee[queue[i].EmployeeId]; !ok {
			logger.Warn("orderQueueEmployee: employee not found")
			continue
		}
		result[i] = mapEmployee[queue[i].EmployeeId]
	}

	return result
}

func OverrideTasks(tasks []*dao.Task, override []*dao.Task) {

	mapOverride := make(map[string]*dao.Task)
	for i := range override {
		mapOverride[override[i].RecurrenceId] = override[i]
	}

	for i := range tasks {
		if _, ok := mapOverride[tasks[i].RecurrenceId]; ok {
			tasks[i] = mapOverride[tasks[i].RecurrenceId]
		}
	}

}

func ExpectTasks(tasks []*dao.Task, expect []*dao.Task) []*dao.Task {
	result := make([]*dao.Task, 0)
	mapExpect := make(map[string]*dao.Task)
	for _, task := range expect {
		mapExpect[task.RecurrenceId] = task
	}

	for i := range tasks {
		if _, ok := mapExpect[tasks[i].RecurrenceId]; !ok {
			result = append(result, tasks[i])
		}
	}

	return result

}
