package scheduling

import (
	"schedule_table/util"

	"github.com/google/uuid"
)

type ITimeLine interface {
	GetWorks() []*Work
	AddWork(work *Work)
	RemoveWork(workId uuid.UUID)
	IsOverlapping(work *Work) bool
}

type TimeLine struct {
	works []*Work
}

func (timeline *TimeLine) GetWorks() []*Work {
	return timeline.works
}

func (timeline *TimeLine) AddWork(work *Work) {
	timeline.works = append(timeline.works, work)
}

func (timeline *TimeLine) RemoveWork(workId uuid.UUID) {
	for i, w := range timeline.works {
		if *w.ReferenceId == workId || w.Id == workId {
			timeline.works = append(timeline.works[:i], timeline.works[i+1:]...)
		}
	}
}

func (timeline *TimeLine) IsOverlapping(work *Work) bool {

	start := work.Start
	end := work.End

	for i := 0; i < len(timeline.works); i++ {
		if util.IsOverlapping(start, end, timeline.works[i].Start, timeline.works[i].End) {
			return true
		}
	}

	return false
}

func NewTimeLine() ITimeLine {
	return &TimeLine{
		works: make([]*Work, 0),
	}
}
