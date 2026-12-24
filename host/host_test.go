package host

import "testing"

func TestParseWeekday(t *testing.T) {
	valid := map[string]int{
		"1": 1, "7": 7,
		"Montag": 1, "montag": 1, "MO": 1, "Mo.": 1, "Monday": 1,
		"Dienstag": 2, "Di": 2, "Tuesday": 2,
		"Mittwoch": 3, "Mi": 3, "Wednesday": 3,
		"Donnerstag": 4, "Do": 4, "Thursday": 4,
		"Freitag": 5, "Fr": 5, "Friday": 5,
		"Samstag": 6, "Sa": 6, "Saturday": 6,
		"Sonntag": 7, "So": 7, "Sunday": 7,
	}
	for text, want := range valid {
		got, err := ParseWeekday(text)
		if err != nil || got != want {
			t.Errorf("ParseWeekday(%q) = %d, %v; erwartet %d", text, got, err, want)
		}
	}

	for _, text := range []string{"", "0", "8", "Mo und Di", "Funday", "-1"} {
		if got, err := ParseWeekday(text); err == nil {
			t.Errorf("ParseWeekday(%q) = %d, Fehler erwartet", text, got)
		}
	}
}

func TestFormatWeekday(t *testing.T) {
	want := []string{"", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag", "Sonntag"}
	for day := 1; day <= 7; day++ {
		if got := FormatWeekday(day); got != want[day] {
			t.Errorf("FormatWeekday(%d) = %q, erwartet %q", day, got, want[day])
		}
	}
}
