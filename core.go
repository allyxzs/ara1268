package main

import (
	"fmt"
	"math"
	"sort"
)

// Task is a repetitive team task (ARA 1268 Team Assistant).
type Task struct {
	Title          string `json:"title"`
	Team           string `json:"team"`
	FrequencyDays  int    `json:"frequency_days"`
	LastDoneDaysAgo int   `json:"last_done_days_ago"`
	Minutes        int    `json:"minutes"`
}

type Planned struct {
	Task
	DueInDays        int     `json:"due_in_days"`
	Status           string  `json:"status"` // overdue | due_today | upcoming
	MonthlyMinutes   float64 `json:"monthly_minutes"`
	AutomationCandidate bool `json:"automation_candidate"`
}

type Summary struct {
	Tasks            int     `json:"tasks"`
	Overdue          int     `json:"overdue"`
	DueWithin2Days   int     `json:"due_within_2_days"`
	MonthlyMinutes   float64 `json:"monthly_minutes"`
	MonthlyHours     float64 `json:"monthly_hours"`
	AutomationCandidates int `json:"automation_candidates"`
	Items            []Planned `json:"items"`
}

func round1(v float64) float64 { return math.Round(v*10) / 10 }

func Plan(tasks []Task) (Summary, error) {
	if len(tasks) == 0 {
		return Summary{}, fmt.Errorf("no tasks")
	}
	s := Summary{Tasks: len(tasks)}
	for _, t := range tasks {
		if t.Title == "" || t.FrequencyDays <= 0 || t.LastDoneDaysAgo < 0 || t.Minutes < 0 {
			return Summary{}, fmt.Errorf("invalid task %q", t.Title)
		}
		due := t.FrequencyDays - t.LastDoneDaysAgo
		status := "upcoming"
		if due < 0 {
			status = "overdue"
			s.Overdue++
		} else if due == 0 {
			status = "due_today"
		}
		if due >= 0 && due <= 2 {
			s.DueWithin2Days++
		}
		monthly := float64(t.Minutes) * 30 / float64(t.FrequencyDays)
		s.MonthlyMinutes += monthly
		auto := t.Minutes >= 30
		if auto {
			s.AutomationCandidates++
		}
		s.Items = append(s.Items, Planned{Task: t, DueInDays: due, Status: status,
			MonthlyMinutes: round1(monthly), AutomationCandidate: auto})
	}
	sort.Slice(s.Items, func(i, j int) bool { return s.Items[i].DueInDays < s.Items[j].DueInDays })
	s.MonthlyMinutes = round1(s.MonthlyMinutes)
	s.MonthlyHours = round1(s.MonthlyMinutes / 60)
	return s, nil
}

func DemoTasks() []Task {
	return []Task{
		{"Weekly report", "Ops", 7, 9, 45},
		{"Shift schedule", "People", 14, 12, 90},
		{"Reminder digest", "Support", 1, 1, 15},
		{"Invoice check", "Finance", 30, 10, 60},
		{"Onboarding checklist", "People", 7, 3, 40},
	}
}

func Demo() Summary {
	s, _ := Plan(DemoTasks())
	return s
}
