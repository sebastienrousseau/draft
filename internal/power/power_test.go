// SPDX-FileCopyrightText: 2026 Sebastien Rousseau
// SPDX-License-Identifier: MIT OR Apache-2.0

package power

import (
	"errors"
	"strings"
	"testing"
)

func TestDarwinPowerAndThermalParsing(t *testing.T) {
	p := Probe{
		GOOS: "darwin",
		Run: func(name string, args ...string) ([]byte, error) {
			if args[1] == "batt" {
				return []byte("Now drawing from 'Battery Power'\n -InternalBattery-0 (id=1) 34%; discharging; 2:10 remaining\n"), nil
			}
			return []byte("Note: No thermal warning level has been recorded\n\tCPU_Speed_Limit = 80\n"), nil
		},
	}
	st, err := p.Sample()
	if err != nil {
		t.Fatal(err)
	}
	if st.OnAC || st.BatteryPercent != 34 || st.Thermal != ThermalSerious {
		t.Fatalf("Sample() = %+v", st)
	}

	if parseDarwinTherm("CPU_Speed_Limit = 65") != ThermalCritical {
		t.Error("expected critical below 70")
	}
	if parseDarwinTherm("CPU_Speed_Limit = 90") != ThermalFair {
		t.Error("expected fair below 95")
	}
	if parseDarwinTherm("CPU_Speed_Limit = 100") != ThermalNominal {
		t.Error("expected nominal at 100")
	}
	// What pmset prints: the format string is in the binary, the levels in
	// IOPM.h.
	for level, want := range map[string]Thermal{"0": ThermalNominal, "5": ThermalSerious, "10": ThermalCritical, "100": ThermalSerious, "110": ThermalCritical, "255": ThermalNominal} {
		if got := parseDarwinTherm("Thermal Warning Level = " + level + "\nNote: No performance warning level has been recorded\n"); got != want {
			t.Errorf("thermal warning level %s = %s, want %s", level, got, want)
		}
	}
	if parseDarwinBatt("Now drawing from 'AC Power'\n").BatteryPercent != -1 {
		t.Error("desktop AC should report -1 battery")
	}

	errProbe := Probe{GOOS: "darwin", Run: func(string, ...string) ([]byte, error) { return nil, errors.New("no pmset") }}
	if _, err := errProbe.Sample(); err == nil {
		t.Error("expected error when pmset batt fails")
	}
}

func TestLinuxAndOtherPowerAndThermalParsing(t *testing.T) {
	files := map[string]string{
		"/sys/class/power_supply/BAT0/capacity": "55\n",
		"/sys/class/power_supply/BAT0/status":   "Discharging\n",
		"/sys/class/power_supply/AC/online":     "0\n",
		"/sys/class/thermal/thermal_zone0/temp": "87000\n",
	}
	p := Probe{
		GOOS: "linux",
		Read: func(path string) ([]byte, error) {
			if v, ok := files[path]; ok {
				return []byte(v), nil
			}
			return nil, errors.New("missing")
		},
	}
	st, err := p.Sample()
	if err != nil || st.OnAC || st.BatteryPercent != 55 || st.Thermal != ThermalSerious {
		t.Fatalf("linux Sample() = %+v, %v", st, err)
	}
	for temp, want := range map[int]Thermal{96000: ThermalCritical, 86000: ThermalSerious, 76000: ThermalFair, 50000: ThermalNominal} {
		if got := linuxThermal(temp); got != want {
			t.Errorf("linuxThermal(%d) = %s, want %s", temp, got, want)
		}
	}
	if ThermalNominal.String() != "nominal" || ThermalFair.String() != "fair" || ThermalSerious.String() != "serious" || ThermalCritical.String() != "critical" {
		t.Error("unexpected Thermal.String values")
	}
	other, err := Probe{GOOS: "windows"}.Sample()
	if err != nil || !other.OnAC || other.BatteryPercent != -1 {
		t.Fatalf("other OS Sample() = %+v, %v", other, err)
	}
}

func TestGateChecksBatteryAndThermalLimits(t *testing.T) {
	if err := (Gate{}).Check(); err != nil {
		t.Fatalf("nil sample gate failed: %v", err)
	}
	failOpen := Gate{MinBattery: 40, Sample: func() (Status, error) { return Status{}, errors.New("unavailable") }}
	if err := failOpen.Check(); err != nil {
		t.Fatalf("probe error must fail open: %v", err)
	}
	lowBatt := Gate{MinBattery: 40, Sample: func() (Status, error) {
		return Status{OnAC: false, BatteryPercent: 25, Thermal: ThermalNominal}, nil
	}}
	if err := lowBatt.Check(); !errors.Is(err, ErrLowBattery) {
		t.Errorf("low battery err = %v", err)
	}
	charging := Gate{MinBattery: 40, Sample: func() (Status, error) {
		return Status{OnAC: true, BatteryPercent: 15, Thermal: ThermalNominal}, nil
	}}
	if err := charging.Check(); err != nil {
		t.Errorf("AC power should not trip low battery: %v", err)
	}
	hot := Gate{MinBattery: 40, Sample: func() (Status, error) {
		return Status{OnAC: true, BatteryPercent: 90, Thermal: ThermalSerious}, nil
	}}
	if err := hot.Check(); !errors.Is(err, ErrThermalThrottle) || !strings.Contains(err.Error(), "serious") {
		t.Errorf("hot host err = %v", err)
	}
}
