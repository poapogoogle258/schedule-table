package scheduling

import (
	"schedule_table/internal/model/dao"
	"slices"
)

func OrderTasks(tasks []*dao.Task) {
	slices.SortFunc(tasks, func(a, b *dao.Task) int {

		if sortByRequire(a, b) != 0 {
			return sortByRequire(a, b)
		}
		// require for tasks option
		if !isRequire(a) && !isRequire(b) && sortByNumber(a, b) != 0 {
			return sortByNumber(a, b)
		}
		if sortByPriority(a, b) != 0 {
			return sortByPriority(a, b)
		}
		if sortByStart(a, b) != 0 {
			return sortByStart(a, b)
		}

		return 0

	})
}

func isRequire(task *dao.Task) bool {
	return task.Number <= task.Description.UseMinNumberPeople
}

func sortByRequire(a, b *dao.Task) int {
	if isRequire(a) && !isRequire(b) {
		return -1
	} else if !isRequire(a) && isRequire(b) {
		return 1
	} else {
		return 0
	}
}

func sortByPriority(a, b *dao.Task) int {
	if a.Priority < b.Priority { // 0 is Biggest
		return -1
	} else if a.Priority > b.Priority {
		return 1
	} else {
		return 0
	}
}

func sortByStart(a, b *dao.Task) int {
	if a.Start.Equal(b.Start) {
		return 0
	} else if a.Start.Before(b.Start) {
		return -1
	} else {
		return 1
	}
}

func sortByNumber(a, b *dao.Task) int {
	if a.Number > b.Number {
		return -1
	} else if a.Number < b.Number {
		return 1
	} else {
		return 0
	}
}
