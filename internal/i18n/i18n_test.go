package i18n

import "testing"

func TestDictsMatch(t *testing.T) {
	if len(dict[RU]) != len(dict[EN]) {
		t.Fatalf("ru=%d en=%d", len(dict[RU]), len(dict[EN]))
	}
	for k := range dict[RU] {
		if _, ok := dict[EN][k]; !ok {
			t.Errorf("missing en key %s", k)
		}
	}
	codes := []string{
		"json", "version", "source", "threads", "st", "mt", "mem", "gpu",
		"disk_seq_read", "disk_seq_write", "disk_rand4k", "ai_pp", "ai_tg",
		"cpu", "size", "rate",
	}
	for _, code := range codes {
		ru := ErrorText(RU, code)
		en := ErrorText(EN, code)
		if ru == "" || en == "" || ru == "err_"+code || en == "err_"+code {
			t.Errorf("code %s not translated (%q / %q)", code, ru, en)
		}
	}
}

func TestAffirmative(t *testing.T) {
	yes := []string{"y", "Y", "yes", "YES", " д ", "Да", "да"}
	no := []string{"", "n", "no", "нет", "yeah", "д а"}
	for _, s := range yes {
		if !Affirmative(s) {
			t.Errorf("want yes for %q", s)
		}
	}
	for _, s := range no {
		if Affirmative(s) {
			t.Errorf("want no for %q", s)
		}
	}
}

func TestParseLang(t *testing.T) {
	if Parse("") != RU || Parse("ru") != RU || Parse("nope") != RU {
		t.Fatal("default")
	}
	if Parse("EN") != EN || Parse("english") != EN {
		t.Fatal("en")
	}
}

func TestErrorTextUnknown(t *testing.T) {
	if got := ErrorText(EN, ""); got != T(EN, "err_unknown") {
		t.Fatal(got)
	}
	if got := ErrorText(RU, "nope"); got == "nope" || got == "" {
		t.Fatal(got)
	}
}
