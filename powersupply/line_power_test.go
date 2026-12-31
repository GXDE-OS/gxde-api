package powersupply

import "testing"

func TestLinePowerTypes(t *testing.T) {
	for _, tc := range []struct {
		kind, scope     string
		hasOnline, want bool
	}{
		{"Mains", "", true, true},
		{"Mains", "System", false, true},
		{"Mains", "Device", true, false},
		{"USB", "System", true, true},
		{"usb", "system", true, true},
		{"USB", "Device", true, false},
		{"USB", "", true, false},
		{"USB", "System", false, false},
		{"USB_PD_DRP", "Device", true, false},
		{"Battery", "System", true, false},
		{"Unknown", "System", true, false},
	} {
		if got := isLinePower(tc.kind, tc.scope, tc.hasOnline); got != tc.want {
			t.Errorf("isLinePower(%q, %q, %t) = %t, want %t", tc.kind, tc.scope, tc.hasOnline, got, tc.want)
		}
	}
	for _, kind := range []string{"USB_DCP", "USB_CDP", "USB_ACA", "USB_C", "USB_PD", "USB_PD_DRP", "BrickID"} {
		if !isLinePower(kind, "System", true) {
			t.Errorf("system input %q not recognized", kind)
		}
	}
}

func TestAggregateOnline(t *testing.T) {
	for _, tc := range []struct {
		readings                []string
		exists, online, wantErr bool
	}{
		{nil, false, false, false},
		{[]string{"0"}, true, false, false},
		{[]string{"1"}, true, true, false},
		{[]string{"0", "0", "1"}, true, true, false},
		{[]string{"1", "0", "0"}, true, true, false},
		{[]string{"0", "0", "0"}, true, false, false},
		{[]string{"0", "2"}, true, true, false},
		{[]string{"", "1"}, true, true, false},
		{[]string{"1", ""}, true, true, false},
		{[]string{"0", ""}, true, false, true},
		{[]string{"bad", "0"}, true, false, true},
	} {
		exists, online, err := aggregateOnline(tc.readings)
		if exists != tc.exists || online != tc.online || (err != nil) != tc.wantErr {
			t.Errorf("aggregateOnline(%q) = (%t, %t, %v), want (%t, %t, error=%t)",
				tc.readings, exists, online, err, tc.exists, tc.online, tc.wantErr)
		}
	}
}
