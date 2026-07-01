package contact

import (
	"fmt"
	"strconv"
	"strings"

	lunar "github.com/6tail/lunar-go/calendar"
)

// LunarToSolar converts a lunar date "YYYY-MM-DD" (lunar) to solar "YYYY-MM-DD".
// Returns the input unchanged (and no error) when the date is empty or invalid,
// so callers can treat the helper as a passthrough in degenerate cases.
func LunarToSolar(lunarDate string) (string, error) {
	if lunarDate == "" {
		return "", nil
	}
	y, m, d, ok := parseDate(lunarDate)
	if !ok {
		return "", fmt.Errorf("invalid lunar date: %s", lunarDate)
	}
	s := lunar.NewLunarFromYmd(y, m, d).GetSolar()
	return fmt.Sprintf("%04d-%02d-%02d", s.GetYear(), s.GetMonth(), s.GetDay()), nil
}

// SolarToLunar converts a solar date "YYYY-MM-DD" to lunar "YYYY-MM-DD".
func SolarToLunar(solarDate string) (string, error) {
	if solarDate == "" {
		return "", nil
	}
	y, m, d, ok := parseDate(solarDate)
	if !ok {
		return "", fmt.Errorf("invalid solar date: %s", solarDate)
	}
	l := lunar.NewSolarFromYmd(y, m, d).GetLunar()
	return fmt.Sprintf("%04d-%02d-%02d", l.GetYear(), l.GetMonth(), l.GetDay()), nil
}

// NormalizeBirthday converts the stored solar birthday per birthday_type.
// If type == "lunar", the input is treated as a lunar date and converted to solar
// (storage is always solar). Otherwise the input is returned as-is.
func NormalizeBirthday(birthdayType, birthday string) (string, error) {
	if birthday == "" {
		return "", nil
	}
	if strings.HasPrefix(strings.ToLower(birthdayType), "lunar") {
		return LunarToSolar(birthday)
	}
	return birthday, nil
}

func parseDate(s string) (y, m, d int, ok bool) {
	parts := strings.Split(s, "-")
	if len(parts) != 3 {
		return 0, 0, 0, false
	}
	yi, err1 := strconv.Atoi(parts[0])
	mi, err2 := strconv.Atoi(parts[1])
	di, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, 0, 0, false
	}
	return yi, mi, di, true
}
