package whatsapp

import "testing"

func TestAppLink(t *testing.T) {
	for _, c := range [][3]string{
		{"https://app.test/", "/payroll/team?employee=1", "https://app.test/payroll/team?employee=1"},
		{"https://app.test", "https://else.test/x", "https://else.test/x"},
		{"", "/payroll/team", ""},
		{"https://app.test", "", ""},
	} {
		if got := AppLink(c[0], c[1]); got != c[2] {
			t.Errorf("AppLink(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}
