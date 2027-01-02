// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package power reads battery charge, power-source and thermal pressure state
// from the operating system so sliced laptop runs can pause cleanly before
// draining a battery or throttling under sustained local inference.
package power

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Thermal describes host thermal pressure.
type Thermal int

// Host thermal pressure levels, from unthrottled to critical.
const (
	ThermalNominal Thermal = iota
	ThermalFair
	ThermalSerious
	ThermalCritical
)

func (t Thermal) String() string {
	switch t {
	case ThermalFair:
		return "fair"
	case ThermalSerious:
		return "serious"
	case ThermalCritical:
		return "critical"
	default:
		return "nominal"
	}
}

// Status is a snapshot of power and thermal conditions. BatteryPercent is -1
// when the host has no battery (for example a desktop or container).
type Status struct {
	OnAC           bool
	BatteryPercent int
	Thermal        Thermal
}

// Errors returned by Gate.Check when a step should pause.
var (
	ErrLowBattery      = errors.New("battery below minimum floor")
	ErrThermalThrottle = errors.New("host under thermal pressure")
)

// Probe reads power and thermal state through injectable OS hooks.
type Probe struct {
	GOOS string
	Run  func(name string, args ...string) ([]byte, error)
	Read func(path string) ([]byte, error)
}

// Sample reads the current power and thermal status.
func (p Probe) Sample() (Status, error) {
	switch p.GOOS {
	case "darwin":
		return p.sampleDarwin()
	case "linux":
		return p.sampleLinux()
	default:
		return Status{OnAC: true, BatteryPercent: -1, Thermal: ThermalNominal}, nil
	}
}

var (
	battPercentPat = regexp.MustCompile(`(\d{1,3})%`)
	// "Thermal Warning Level = 100"; without one, pmset says none is recorded.
	warningPat    = regexp.MustCompile(`(?i)thermal warning level\s*=\s*(\d+)`)
	speedLimitPat = regexp.MustCompile(`CPU_Speed_Limit\s*=\s*(\d+)`)
)

func (p Probe) sampleDarwin() (Status, error) {
	out, err := p.Run("pmset", "-g", "batt")
	if err != nil {
		return Status{}, err
	}
	s := parseDarwinBatt(string(out))
	if therm, terr := p.Run("pmset", "-g", "therm"); terr == nil {
		s.Thermal = parseDarwinTherm(string(therm))
	}
	return s, nil
}

func parseDarwinBatt(out string) Status {
	s := Status{
		OnAC:           strings.Contains(out, "AC Power") || !strings.Contains(out, "Battery Power"),
		BatteryPercent: -1,
	}
	if m := battPercentPat.FindStringSubmatch(out); m != nil {
		pct, _ := strconv.Atoi(m[1])
		s.BatteryPercent = min(100, max(0, pct))
	}
	return s
}

func parseDarwinTherm(out string) Thermal {
	if m := speedLimitPat.FindStringSubmatch(out); m != nil {
		limit, _ := strconv.Atoi(m[1])
		switch {
		case limit < 70:
			return ThermalCritical
		case limit < 85:
			return ThermalSerious
		case limit < 95:
			return ThermalFair
		}
	}
	if m := warningPat.FindStringSubmatch(out); m != nil {
		switch m[1] { // kIOPMThermalLevel in IOKit's IOPM.h
		case "5", "100": // danger, and the warning before it
			return ThermalSerious
		case "10", "110": // critical, and the trap before a shutdown
			return ThermalCritical
		}
	}
	return ThermalNominal
}

func (p Probe) sampleLinux() (Status, error) {
	s := Status{OnAC: true, BatteryPercent: -1, Thermal: ThermalNominal}
	if capBytes, err := p.Read("/sys/class/power_supply/BAT0/capacity"); err == nil {
		if pct, perr := strconv.Atoi(strings.TrimSpace(string(capBytes))); perr == nil {
			s.BatteryPercent = min(100, max(0, pct))
		}
		statusBytes, _ := p.Read("/sys/class/power_supply/BAT0/status")
		state := strings.ToLower(strings.TrimSpace(string(statusBytes)))
		s.OnAC = state != "discharging"
	}
	if acBytes, err := p.Read("/sys/class/power_supply/AC/online"); err == nil {
		s.OnAC = strings.TrimSpace(string(acBytes)) == "1"
	}
	if tempBytes, err := p.Read("/sys/class/thermal/thermal_zone0/temp"); err == nil {
		if milliC, terr := strconv.Atoi(strings.TrimSpace(string(tempBytes))); terr == nil {
			s.Thermal = linuxThermal(milliC)
		}
	}
	return s, nil
}

func linuxThermal(milliC int) Thermal {
	switch {
	case milliC >= 95000:
		return ThermalCritical
	case milliC >= 85000:
		return ThermalSerious
	case milliC >= 75000:
		return ThermalFair
	default:
		return ThermalNominal
	}
}

// Gate decides whether the host is within battery and thermal limits to start
// the next model step.
type Gate struct {
	MinBattery int
	MaxThermal Thermal
	Sample     func() (Status, error)
}

// Check returns nil when another step may start, or an error wrapping
// ErrLowBattery or ErrThermalThrottle when the run should pause. A probe error
// fails open so a container without power management is never blocked.
func (g Gate) Check() error {
	if g.Sample == nil {
		return nil
	}
	st, err := g.Sample()
	if err != nil {
		return nil
	}
	if g.MinBattery > 0 && !st.OnAC && st.BatteryPercent >= 0 && st.BatteryPercent < g.MinBattery {
		return fmt.Errorf("%w (%d%% < %d%% on battery)", ErrLowBattery, st.BatteryPercent, g.MinBattery)
	}
	maxTherm := g.MaxThermal
	if maxTherm <= 0 {
		maxTherm = ThermalFair
	}
	if st.Thermal > maxTherm {
		return fmt.Errorf("%w (%s)", ErrThermalThrottle, st.Thermal)
	}
	return nil
}
