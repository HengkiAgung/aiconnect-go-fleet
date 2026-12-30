// The fleet: invented units with their service intervals, and the questions the tools ask of them.
package main

import (
	"fmt"
	"sort"
	"strings"
)

type Service struct {
	Date      string `json:"date"`
	HourMeter int    `json:"hourMeter"`
	Work      string `json:"work"`
}

type Unit struct {
	Code          string    `json:"code"`
	Type          string    `json:"type"`
	Site          string    `json:"site"`
	Status        string    `json:"status"`
	HourMeter     int       `json:"hourMeter"`
	ServiceEvery  int       `json:"serviceEveryHours"`
	LastServiceAt int       `json:"lastServiceAtHours"`
	History       []Service `json:"-"`
}

// HoursLeft is negative when the unit is past its service.
func (u Unit) HoursLeft() int { return u.LastServiceAt + u.ServiceEvery - u.HourMeter }

type Due struct {
	Code      string `json:"code"`
	Type      string `json:"type"`
	Site      string `json:"site"`
	HoursLeft int    `json:"hoursLeft"`
	Overdue   bool   `json:"overdue"`
}

var unitTypes = []string{"dump_truck", "excavator", "grader", "water_truck"}
var unitStatuses = []string{"ready", "breakdown", "in_service"}

// Every unit, site and date here is invented.
var fleet = []Unit{
	{"DT-101", "dump_truck", "North Pit", "ready", 12480, 250, 12260, []Service{
		{"2026-11-28", 12260, "Engine oil and filters"}, {"2026-11-02", 12010, "Brake adjustment"}}},
	{"DT-102", "dump_truck", "North Pit", "breakdown", 9875, 250, 9600, []Service{
		{"2026-11-15", 9600, "Engine oil and filters"}, {"2026-10-20", 9350, "Front tyres replaced"}}},
	{"DT-103", "dump_truck", "South Pit", "ready", 7120, 250, 7090, []Service{
		{"2026-12-22", 7090, "Engine oil, coolant flush"}}},
	{"EX-201", "excavator", "North Pit", "ready", 15310, 500, 14850, []Service{
		{"2026-10-30", 14850, "Hydraulic filters"}, {"2026-08-19", 14350, "Bucket teeth replaced"}}},
	{"EX-202", "excavator", "South Pit", "in_service", 11040, 500, 10520, []Service{
		{"2026-10-08", 10520, "Hydraulic hose, boom cylinder"}}},
	{"GR-301", "grader", "Haul Road", "ready", 6405, 250, 6300, []Service{
		{"2026-12-05", 6300, "Blade edge, engine oil"}}},
	{"WT-401", "water_truck", "Haul Road", "ready", 8230, 250, 8015, []Service{
		{"2026-11-21", 8015, "Pump seal, engine oil"}}},
}

func findUnits(kind, status string) []Unit {
	found := []Unit{}
	for _, u := range fleet {
		if (kind == "" || u.Type == kind) && (status == "" || u.Status == status) {
			found = append(found, u)
		}
	}
	return found
}

// serviceDue lists the units due within the given hours, the most overdue first.
func serviceDue(withinHours int) []Due {
	due := []Due{}
	for _, u := range fleet {
		if left := u.HoursLeft(); left <= withinHours {
			due = append(due, Due{u.Code, u.Type, u.Site, left, left < 0})
		}
	}
	sort.SliceStable(due, func(i, j int) bool { return due[i].HoursLeft < due[j].HoursLeft })
	return due
}

// unitHistory names the known codes in its error, so the model can correct a mistyped one.
func unitHistory(code string) (Unit, error) {
	codes := make([]string, 0, len(fleet))
	for _, u := range fleet {
		if strings.EqualFold(u.Code, strings.TrimSpace(code)) {
			return u, nil
		}
		codes = append(codes, u.Code)
	}
	return Unit{}, fmt.Errorf("no unit has the code %q. The codes are %s", code, strings.Join(codes, ", "))
}
