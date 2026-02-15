package system

import (
	"fmt"
	"os/exec"
	"strings"
)

// Adds route if one does not already exist
func (l *Linux) AddRoute(rule RouteRule) (err error) {
	exists, err := l.RouteExists(rule)
	if err != nil {
		return
	}
	if exists {
		return
	}

	cmd := exec.Command("ip", "route", "add",
		rule.Destination,
		"via", rule.Gateway,
		"dev", rule.Interface,
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("add route failed: %s: %w", string(out), err)
		return
	}
	return
}

// Checks if a route to the destination already exists
func (l *Linux) RouteExists(rule RouteRule) (exists bool, err error) {
	cmd := exec.Command("ip", "route", "show", rule.Destination)
	out, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("show route failed: %s: %w", string(out), err)
		return
	}

	exists = strings.Contains(string(out), rule.Destination)
	return
}

// Removes route if it exists
func (l *Linux) DeleteRoute(rule RouteRule) (err error) {
	exists, err := l.RouteExists(rule)
	if err != nil {
		return
	}
	if !exists {
		return
	}

	cmd := exec.Command("ip", "route", "del",
		rule.Destination,
		"via", rule.Gateway,
		"dev", rule.Interface,
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("delete route failed: %s: %w", string(out), err)
		return
	}
	return
}
