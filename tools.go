// The three read-only tools the chat may call, and the check of the arguments a model sends.
package main

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
)

type object = map[string]any

const defaultWithinHours = 50

func readOnly(name, title, description string, properties object, required ...string) object {
	schema := object{"type": "object", "properties": properties}
	if len(required) > 0 {
		schema["required"] = required
	}
	return object{
		"name": name, "title": title, "description": description, "inputSchema": schema,
		"annotations": object{"readOnlyHint": true},
	}
}

var toolList = []object{
	readOnly("list_units", "List units",
		"List the fleet's units, by type and status. With no arguments it lists every unit.", object{
			"type":   object{"type": "string", "enum": unitTypes, "description": "Leave it out for any type."},
			"status": object{"type": "string", "enum": unitStatuses, "description": "Leave it out for any status."},
		}),
	readOnly("service_due", "Service due",
		"List the units whose service is overdue or due soon, the most overdue first. Negative hoursLeft means overdue.",
		object{"withinHours": object{"type": "integer", "minimum": 0,
			"description": "Engine hours to look ahead. 50 when left out, 0 for overdue units and units due now."}}),
	readOnly("unit_history", "Service history", "Read one unit's state and its past services.",
		object{"code": object{"type": "string", "description": "The unit's code, such as DT-101."}}, "code"),
}

// choice reads an optional value of a fixed list. A value outside it is an error the model can correct,
// since an ignored filter would answer about the wrong units.
func choice(args object, key string, allowed []string) (string, error) {
	value, given := args[key]
	if !given || value == nil {
		return "", nil
	}
	if text, ok := value.(string); ok && slices.Contains(allowed, text) {
		return text, nil
	}
	return "", fmt.Errorf("%s must be one of %s, or left out", key, strings.Join(allowed, ", "))
}

// hours accepts 50 and "50", since models write numbers as text at times.
func hours(args object) (int, error) {
	value, given := args["withinHours"]
	if !given || value == nil {
		return defaultWithinHours, nil
	}
	number, ok := value.(float64)
	if text, isText := value.(string); isText {
		parsed, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
		number, ok = parsed, err == nil
	}
	if !ok || number < 0 || number > 1e6 || number != math.Trunc(number) {
		return 0, fmt.Errorf("withinHours must be a whole number of hours, 0 or more, or left out")
	}
	return int(number), nil
}

func runTool(name string, args object) (any, error) {
	switch name {
	case "list_units":
		kind, err := choice(args, "type", unitTypes)
		if err != nil {
			return nil, err
		}
		status, err := choice(args, "status", unitStatuses)
		if err != nil {
			return nil, err
		}
		return object{"units": findUnits(kind, status)}, nil
	case "service_due":
		within, err := hours(args)
		if err != nil {
			return nil, err
		}
		return object{"withinHours": within, "due": serviceDue(within)}, nil
	case "unit_history":
		code, _ := args["code"].(string)
		unit, err := unitHistory(code)
		if err != nil {
			return nil, err
		}
		return object{"unit": unit, "hoursLeft": unit.HoursLeft(), "history": unit.History}, nil
	}
	return nil, errUnknownTool
}

// toolResult puts a failure in the result with isError, as MCP asks, so the model reads it and tries again.
func toolResult(value any, err error) object {
	if err != nil {
		return object{"content": []object{{"type": "text", "text": err.Error()}}, "isError": true}
	}
	text, _ := json.Marshal(value)
	return object{"content": []object{{"type": "text", "text": string(text)}}}
}
