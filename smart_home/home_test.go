package home_test

import (
	"slices"
	"testing"

	home "smart_home"
)

func TestANewLampIsOffAtFullBrightness(t *testing.T) {
	lamp := home.NewLamp("Desk lamp")
	if lamp.IsOn() || lamp.Brightness() != 100 {
		t.Errorf("new lamp: on=%v brightness=%d, want off at 100", lamp.IsOn(), lamp.Brightness())
	}
}

func TestLampAcceptsBrightnessFromZeroToOneHundred(t *testing.T) {
	lamp := home.NewLamp("Desk lamp")
	if err := lamp.SetBrightness(0); err != nil {
		t.Errorf("SetBrightness(0) = %v, want no error", err)
	}
	if err := lamp.SetBrightness(100); err != nil {
		t.Errorf("SetBrightness(100) = %v, want no error", err)
	}
}

func TestLampRejectsBrightnessOutsideZeroToOneHundred(t *testing.T) {
	lamp := home.NewLamp("Desk lamp")
	if err := lamp.SetBrightness(-1); err == nil {
		t.Error("SetBrightness(-1) succeeded, want an error")
	}
	if err := lamp.SetBrightness(101); err == nil {
		t.Error("SetBrightness(101) succeeded, want an error")
	}
}

func TestDimSetsEveryLampAndLeavesPlugsAlone(t *testing.T) {
	desk, fan, ceiling := home.NewLamp("Desk lamp"), home.NewPlug("Fan"), home.NewLamp("Ceiling")
	if err := home.Dim([]home.Appliance{desk, fan, ceiling}, 30); err != nil {
		t.Fatalf("Dim = %v, want no error", err)
	}
	if desk.Brightness() != 30 || ceiling.Brightness() != 30 {
		t.Errorf("brightness = %d, %d, want 30, 30", desk.Brightness(), ceiling.Brightness())
	}
}

func TestDimRejectsAnImpossibleBrightness(t *testing.T) {
	if err := home.Dim([]home.Appliance{home.NewLamp("Desk lamp")}, 150); err == nil {
		t.Error("Dim(150) succeeded, want an error")
	}
}

func TestAllOffSwitchesEverythingOff(t *testing.T) {
	lamp, fan, hall := home.NewLamp("Desk lamp"), home.NewPlug("Fan"), home.NewLamp("Hall")
	lamp.TurnOn()
	fan.TurnOn()
	home.AllOff([]home.Appliance{lamp, fan, hall})
	if lamp.IsOn() || fan.IsOn() || hall.IsOn() {
		t.Errorf("after AllOff: lamp on=%v, fan on=%v, hall on=%v, want all off", lamp.IsOn(), fan.IsOn(), hall.IsOn())
	}
}

func TestStatusShowsBrightnessOnlyForLampsThatAreOn(t *testing.T) {
	desk, fan, hall := home.NewLamp("Desk lamp"), home.NewPlug("Fan"), home.NewLamp("Hall")
	desk.TurnOn()
	if err := desk.SetBrightness(40); err != nil {
		t.Fatal(err)
	}
	fan.TurnOn()
	got := home.Status([]home.Appliance{desk, fan, hall})
	want := []string{"Desk lamp: on at 40%", "Fan: on", "Hall: off"}
	if !slices.Equal(got, want) {
		t.Errorf("Status = %q, want %q", got, want)
	}
}
