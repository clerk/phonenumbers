package carrier

import (
	"sync"
	"testing"

	"github.com/nyaruka/phonenumbers/v2"
)

func TestGetNameWithPrefixForValidNumber(t *testing.T) {
	tests := []struct {
		num            string
		lang           string
		expectedName   string
		expectedPrefix int
	}{
		{num: "+8613702032331", lang: "en", expectedName: "China Mobile", expectedPrefix: 86137},
		{num: "+8613702032331", lang: "zh", expectedName: "中国移动", expectedPrefix: 86137},
		{num: "+447624457747", lang: "en", expectedName: "Manx Telecom", expectedPrefix: 447624},
		{num: "+213564123456", lang: "en", expectedName: "Ooredoo", expectedPrefix: 2135},
		{num: "+213565123456", lang: "en", expectedName: "Ooredoo", expectedPrefix: 2135},
		{num: "+61491570156", lang: "en", expectedName: "Telstra", expectedPrefix: 6149},
		// no carrier data for the number
		{num: "+16505779915", lang: "en", expectedName: "", expectedPrefix: 0},
		{num: "+201987654321", lang: "en", expectedName: "", expectedPrefix: 0},
		// no data for the requested language (and no English fallback)
		{num: "+8613702032331", lang: "notFound", expectedName: "", expectedPrefix: 0},
	}

	for _, test := range tests {
		number, err := phonenumbers.Parse(test.num, "ZZ")
		if err != nil {
			t.Fatalf("Failed to parse number %s: %s", test.num, err)
		}
		gotName, gotPrefix, err := GetNameWithPrefixForValidNumber(number, test.lang)
		if err != nil {
			t.Fatalf("Failed to get carrier with prefix for %s: %s", test.num, err)
		}
		if gotName != test.expectedName || gotPrefix != test.expectedPrefix {
			t.Errorf("GetNameWithPrefixForValidNumber(%q, %q) = (%q, %d), want (%q, %d)",
				test.num, test.lang, gotName, gotPrefix, test.expectedName, test.expectedPrefix)
		}
	}
}

func TestGetNameWithPrefixForNumber(t *testing.T) {
	mobile, err := phonenumbers.Parse("+447624457747", "ZZ")
	if err != nil {
		t.Fatalf("Failed to parse mobile number: %s", err)
	}
	name, prefix, err := GetNameWithPrefixForNumber(mobile, "en")
	if err != nil {
		t.Fatalf("GetNameWithPrefixForNumber(mobile) error: %s", err)
	}
	if name != "Manx Telecom" || prefix != 447624 {
		t.Errorf("GetNameWithPrefixForNumber(mobile) = (%q, %d), want (%q, %d)",
			name, prefix, "Manx Telecom", 447624)
	}

	// Fixed-line number is filtered out by the mobile guard.
	fixed, err := phonenumbers.Parse("+442071838750", "ZZ")
	if err != nil {
		t.Fatalf("Failed to parse fixed-line number: %s", err)
	}
	name, prefix, err = GetNameWithPrefixForNumber(fixed, "en")
	if err != nil {
		t.Fatalf("GetNameWithPrefixForNumber(fixed) error: %s", err)
	}
	if name != "" || prefix != 0 {
		t.Errorf("GetNameWithPrefixForNumber(fixed) = (%q, %d), want (\"\", 0)", name, prefix)
	}
}

func TestGetNameWithPrefixForValidNumberConcurrency(t *testing.T) {
	number, err := phonenumbers.Parse("+8613702032331", "ZZ")
	if err != nil {
		t.Fatalf("Failed to parse number: %s", err)
	}

	var wg sync.WaitGroup
	for range 10 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			name, prefix, err := GetNameWithPrefixForValidNumber(number, "en")
			if err != nil {
				t.Errorf("Failed to get carrier with prefix: %s", err)
			}
			if name != "China Mobile" || prefix != 86137 {
				t.Errorf("got (%q, %d), want (%q, %d)", name, prefix, "China Mobile", 86137)
			}
		}()
	}
	wg.Wait()
}
