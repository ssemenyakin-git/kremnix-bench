package sysinfo

import "testing"

func TestNormalizeCPUBrand(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"AMD Ryzen 7 8745HS w/ Radeon 780M Graphics", "AMD Ryzen 7 8745HS"},
		{"Intel(R) Core(TM) Ultra 7 155H", "Intel Core Ultra 7 155H"},
		{"Intel(R) Core(TM) i7-8700 CPU @ 3.20GHz", "Intel Core i7-8700"},
		{"Intel(R) Xeon(R) CPU E5-2680 v4 @ 2.40GHz", "Intel Xeon CPU E5-2680 v4"},
		{"AMD Ryzen 5 3600 6-Core Processor", "AMD Ryzen 5 3600"},
		{"AMD Ryzen 5 5600G with Radeon Graphics", "AMD Ryzen 5 5600G"},
		{"AMD Ryzen 7 7840HS with Radeon 780M Graphics", "AMD Ryzen 7 7840HS"},
		{"AMD Ryzen 7 8745HS w/ Radeon(TM) 780M Graphics", "AMD Ryzen 7 8745HS"},
		{"12th Gen Intel(R) Core(TM) i7-12700K", "12th Gen Intel Core i7-12700K"},
		{"  Intel(R)   Core(TM)   i5-8250U CPU @ 1.60GHz  ", "Intel Core i5-8250U"},
		{"AMD Ryzen 7 8745HS", "AMD Ryzen 7 8745HS"},
		{"Intel(R) Core(TM) i7-12700H CPU @ 2.30GHz", "Intel Core i7-12700H"},
		{"AMD EPYC 7763 64-Core Processor", "AMD EPYC 7763"},
	}
	for _, tc := range cases {
		got := NormalizeCPUBrand(tc.in)
		if got != tc.want {
			t.Errorf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
		}
		if again := NormalizeCPUBrand(got); again != got {
			t.Errorf("not idempotent: %q -> %q", got, again)
		}
	}
}

func TestMHzFromBrand(t *testing.T) {
	if got := mhzFromBrand("Intel(R) Core(TM) i7-8700 CPU @ 3.20GHz"); got != 3200 {
		t.Fatal(got)
	}
	if got := mhzFromBrand("CPU @ 2,30 GHz"); got != 2300 {
		t.Fatal(got)
	}
	if mhzFromBrand("AMD Ryzen 7 8745HS w/ Radeon 780M Graphics") != 0 {
		t.Fatal("no freq")
	}
}
