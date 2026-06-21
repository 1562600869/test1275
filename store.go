package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"sync"
)

const dataFile = "data.json"

type Store struct {
	mu   sync.Mutex
	data *Database
}

func NewStore() *Store {
	return &Store{
		data: &Database{
			Elders:    []Elder{},
			Services:  []Service{},
			Schedules: []Schedule{},
		},
	}
}

func (s *Store) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := os.Open(dataFile)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	bytes, err := ioutil.ReadAll(f)
	if err != nil {
		return err
	}

	if len(bytes) == 0 {
		return nil
	}

	return json.Unmarshal(bytes, s.data)
}

func (s *Store) saveLocked() error {
	bytes, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	return ioutil.WriteFile(dataFile, bytes, 0644)
}

func (s *Store) Transaction(fn func(*Database) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	snapshot := &Database{}
	*snapshot = *s.data
	snapshot.Elders = append([]Elder(nil), s.data.Elders...)
	snapshot.Services = append([]Service(nil), s.data.Services...)
	snapshot.Schedules = append([]Schedule(nil), s.data.Schedules...)

	if err := fn(s.data); err != nil {
		s.data = snapshot
		return err
	}

	return s.saveLocked()
}

func (s *Store) AddElder(e Elder) error {
	return s.Transaction(func(db *Database) error {
		for _, old := range db.Elders {
			if old.ID == e.ID {
				return fmt.Errorf("老人ID已存在：%s", e.ID)
			}
		}
		db.Elders = append(db.Elders, e)
		return nil
	})
}

func (s *Store) AddService(svc Service) error {
	return s.Transaction(func(db *Database) error {
		for _, old := range db.Services {
			if old.ID == svc.ID {
				return fmt.Errorf("服务ID已存在：%s", svc.ID)
			}
		}
		db.Services = append(db.Services, svc)
		return nil
	})
}

func (s *Store) AddSchedule(sch Schedule) error {
	return s.Transaction(func(db *Database) error {
		for _, old := range db.Schedules {
			if old.ID == sch.ID {
				return fmt.Errorf("安排ID已存在：%s", sch.ID)
			}
			if old.ElderID == sch.ElderID && old.ServiceID == sch.ServiceID && old.Date == sch.Date {
				return fmt.Errorf("同一老人同一天同一服务已安排，无法重复安排")
			}
		}

		elderFound := false
		for _, e := range db.Elders {
			if e.ID == sch.ElderID {
				elderFound = true
				break
			}
		}
		if !elderFound {
			return fmt.Errorf("老人ID不存在：%s", sch.ElderID)
		}

		serviceFound := false
		for _, svc := range db.Services {
			if svc.ID == sch.ServiceID {
				serviceFound = true
				break
			}
		}
		if !serviceFound {
			return fmt.Errorf("服务ID不存在：%s", sch.ServiceID)
		}

		db.Schedules = append(db.Schedules, sch)
		return nil
	})
}

func (s *Store) CompleteSchedule(id, feedback, completedAt, date string) error {
	return s.Transaction(func(db *Database) error {
		for i, sch := range db.Schedules {
			if sch.ID == id {
				if sch.Status != ScheduleStatusPending {
					return fmt.Errorf("只有待完成状态才能标记完成，当前状态：%s", sch.Status)
				}
				if sch.Date != date {
					return fmt.Errorf("安排日期不匹配，该安排日期为：%s", sch.Date)
				}
				db.Schedules[i].Status = ScheduleStatusComplete
				db.Schedules[i].Feedback = feedback
				db.Schedules[i].CompletedAt = completedAt
				return nil
			}
		}
		return fmt.Errorf("安排ID不存在：%s", id)
	})
}

func (s *Store) GetElder(id string) (Elder, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range s.data.Elders {
		if e.ID == id {
			return e, true
		}
	}
	return Elder{}, false
}

func (s *Store) GetService(id string) (Service, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, svc := range s.data.Services {
		if svc.ID == id {
			return svc, true
		}
	}
	return Service{}, false
}

func (s *Store) GetSchedulesByMonth(month string) []Schedule {
	s.mu.Lock()
	defer s.mu.Unlock()
	var result []Schedule
	for _, sch := range s.data.Schedules {
		if len(sch.Date) >= 7 && sch.Date[:7] == month {
			result = append(result, sch)
		}
	}
	return result
}

func (s *Store) GetSchedulesByElderAndMonth(elderID, month string) []Schedule {
	s.mu.Lock()
	defer s.mu.Unlock()
	var result []Schedule
	for _, sch := range s.data.Schedules {
		if sch.ElderID == elderID && len(sch.Date) >= 7 && sch.Date[:7] == month {
			result = append(result, sch)
		}
	}
	return result
}

func (s *Store) GetServiceTypeByID(id string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, svc := range s.data.Services {
		if svc.ID == id {
			return svc.Type
		}
	}
	return ""
}
