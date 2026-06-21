package main

import (
	"errors"
	"strings"
)

const (
	ElderTypeSelf     = "自理"
	ElderTypeSemi     = "半自理"
	ElderTypeDisabled = "不能自理"

	ServiceTypeBath      = "助浴"
	ServiceTypeMeal      = "送餐"
	ServiceTypeMedical   = "陪医"
	ServiceTypeHousework = "家政"
	ServiceTypeCounsel   = "心理慰藉"

	ScheduleStatusPending  = "待完成"
	ScheduleStatusComplete = "已完成"

	FeedbackGood    = "好"
	FeedbackNormal  = "一般"
	FeedbackPoor    = "差"
)

var (
	ValidElderTypes   = []string{ElderTypeSelf, ElderTypeSemi, ElderTypeDisabled}
	ValidServiceTypes = []string{ServiceTypeBath, ServiceTypeMeal, ServiceTypeMedical, ServiceTypeHousework, ServiceTypeCounsel}
	ValidFeedbacks    = []string{FeedbackGood, FeedbackNormal, FeedbackPoor}
)

type Elder struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Phone string `json:"phone"`
	Age   int    `json:"age"`
	Addr  string `json:"addr"`
	Type  string `json:"type"`
}

type Service struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Duration int    `json:"duration"`
}

type Schedule struct {
	ID          string `json:"id"`
	ElderID     string `json:"elder_id"`
	ServiceID   string `json:"service_id"`
	Date        string `json:"date"`
	Worker      string `json:"worker"`
	Status      string `json:"status"`
	Feedback    string `json:"feedback,omitempty"`
	CompletedAt string `json:"completed_at,omitempty"`
}

type Database struct {
	Elders    []Elder    `json:"elders"`
	Services  []Service  `json:"services"`
	Schedules []Schedule `json:"schedules"`
}

func ValidateElderType(t string) error {
	t = strings.TrimSpace(t)
	for _, v := range ValidElderTypes {
		if t == v {
			return nil
		}
	}
	return errors.New("老人类型无效，必须是：自理/半自理/不能自理")
}

func ValidateServiceType(t string) error {
	t = strings.TrimSpace(t)
	for _, v := range ValidServiceTypes {
		if t == v {
			return nil
		}
	}
	return errors.New("服务类型无效，必须是：助浴/送餐/陪医/家政/心理慰藉")
}

func ValidateFeedback(f string) error {
	f = strings.TrimSpace(f)
	for _, v := range ValidFeedbacks {
		if f == v {
			return nil
		}
	}
	return errors.New("反馈无效，必须是：好/一般/差")
}
