package model

import (
	"slices"

	"github.com/nyaruka/phonenumbers"
)

// phoneCountries are the regions libphonenumber has numbering plans for,
// the same data the apps' number fields mask and check with.
var phoneCountries = func() []string {
	regions := make([]string, 0, 250)
	for region := range phonenumbers.GetSupportedRegions() {
		regions = append(regions, region)
	}
	slices.Sort(regions)
	return regions
}()

// IsPhoneCountry says whether code is a region with a numbering plan.
func IsPhoneCountry(code string) bool {
	_, found := slices.BinarySearch(phoneCountries, code)
	return found
}

// PhoneCountry is the region a number in E.164 form belongs to, such as KG
// for +996 555 123 456; "" where its plan names none. Countries sharing a
// country code are told apart by their numbering plans (+7 7xx is KZ).
func PhoneCountry(number string) string {
	parsed, err := phonenumbers.Parse(number, "")
	if err != nil {
		return ""
	}
	region := phonenumbers.GetRegionCodeForNumber(parsed)
	if region == phonenumbers.UNKNOWN_REGION || region == "001" {
		return ""
	}
	return region
}
