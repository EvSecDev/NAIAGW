package system

import (
	"fmt"
	"naiagw/internal/log"
	"os/exec"
	"strings"
)

// Adds route if one does not already exist.
// Gateway address is optional.
func (l *Linux) AddRoute(rule RouteRule) (err error) {
	exists, err := l.RouteExists(rule)
	if err != nil {
		return
	}
	if exists {
		return
	}

	var cmd *exec.Cmd
	if rule.Gateway != "" {
		l.Logger.NewChild(log.NSrouting).Info(log.VerbosityStandard,
			"Adding route to %q through %q out interface %q",
			rule.Destination, rule.Gateway, rule.Interface)

		cmd = exec.Command("ip", "route", "add",
			rule.Destination,
			"via", rule.Gateway,
			"dev", rule.Interface,
		)
	} else {
		l.Logger.NewChild(log.NSrouting).Info(log.VerbosityStandard,
			"Adding route to %q out interface %q",
			rule.Destination, rule.Interface)

		cmd = exec.Command("ip", "route", "add",
			rule.Destination,
			"dev", rule.Interface,
		)
	}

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

	var cmd *exec.Cmd
	if rule.Gateway != "" {
		l.Logger.NewChild(log.NSrouting).Info(log.VerbosityStandard,
			"Removing route to %q through %q out interface %q",
			rule.Destination, rule.Gateway, rule.Interface)

		cmd = exec.Command("ip", "route", "del",
			rule.Destination,
			"via", rule.Gateway,
			"dev", rule.Interface,
		)
	} else {
		l.Logger.NewChild(log.NSrouting).Info(log.VerbosityStandard,
			"Removing route to %q out interface %q",
			rule.Destination, rule.Interface)

		cmd = exec.Command("ip", "route", "del",
			rule.Destination,
			"dev", rule.Interface,
		)
	}

	out, err := cmd.CombinedOutput()
	if err != nil {
		err = fmt.Errorf("delete route failed: %s: %w", string(out), err)
		return
	}
	return
}
