package grade

import "testing"

func TestRAM(t *testing.T) {
	if RAM(40000) != Excellent || RAM(20000) != Good || RAM(19999) != Weak {
		t.Fatalf("%s %s %s", RAM(40000), RAM(20000), RAM(19999))
	}
	if RAM(0) != Weak {
		t.Fatal(RAM(0))
	}
}

func TestDisk(t *testing.T) {
	if Disk(3000, 10000) != Excellent {
		t.Fatal("fast")
	}
	if Disk(499, 10000) != Good {
		t.Fatal("slow sequential caps excellent")
	}
	if Disk(100, 3000) != Good {
		t.Fatal("good stays good")
	}
	if Disk(3000, 2999) != Weak {
		t.Fatal("slow random")
	}
	if Disk(500, 10000) != Excellent {
		t.Fatal("500 does not cap")
	}
	if Disk(499, 3000) != Good {
		t.Fatal("cap does not lower good")
	}
}

func TestNormalize(t *testing.T) {
	if Normalize(" Excellent ") != Excellent || Normalize("GOOD") != Good || Normalize("weak") != Weak {
		t.Fatal("known")
	}
	if Normalize("") != "" || Normalize("great") != "" {
		t.Fatal("unknown")
	}
}
