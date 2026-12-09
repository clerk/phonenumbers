package carrier

import (
	"github.com/nyaruka/phonenumbers/v2"
)

// GetNameWithPrefixForValidNumber returns the carrier name and matched numeric
// prefix (without leading '+') for a valid phone number. Note due to number
// porting this is only a guess; there is no guarantee of its accuracy.
// Returns ("", 0, nil) when no carrier prefix matches.
func GetNameWithPrefixForValidNumber(number *phonenumbers.PhoneNumber, lang string) (string, int, error) {
	e164 := phonenumbers.Format(number, phonenumbers.E164)
	return mapper.ValueForNumber(lang, 10, e164)
}

// GetNameWithPrefixForNumber returns the carrier name and matched numeric
// prefix (without leading '+') for numbers of a mobile type, matching
// GetNameForNumber's mobile guard. Returns ("", 0, nil) otherwise.
func GetNameWithPrefixForNumber(number *phonenumbers.PhoneNumber, lang string) (string, int, error) {
	if isMobile(phonenumbers.GetNumberType(number)) {
		return GetNameWithPrefixForValidNumber(number, lang)
	}
	return "", 0, nil
}
