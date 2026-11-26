package temporal

import "strings"

// localeDataFor looks up the tabulated data of a locale, falling back to the
// language subtag, as the runtime's locale resolution does.
func localeDataFor(tag string) (localeInfo, bool) {
	base, _ := splitLocaleExtensions(tag)
	if data, ok := localeTable[base]; ok {
		return localeInfo{
			defaultCalendar:  data.defaultCalendar,
			defaultNumbering: data.defaultNumbering,
			defaultHourCycle: data.defaultHourCycle,
		}, true
	}
	language := base
	if index := strings.IndexByte(base, '-'); index > 0 {
		language = base[:index]
	}
	if data, ok := localeTable[language]; ok {
		return localeInfo{
			defaultCalendar:  data.defaultCalendar,
			defaultNumbering: data.defaultNumbering,
			defaultHourCycle: data.defaultHourCycle,
		}, true
	}
	return localeInfo{defaultCalendar: "gregory", defaultNumbering: "latn", defaultHourCycle: "h12"}, false
}

// localeNames gives access to the tabulated names of a locale.
type localeNames struct {
	data localeNameData
}

func localeNamesFor(tag string) localeNames {
	base, _ := splitLocaleExtensions(tag)
	if data, ok := localeTable[base]; ok {
		return localeNames{data: data}
	}
	language := base
	if index := strings.IndexByte(base, '-'); index > 0 {
		language = base[:index]
	}
	if data, ok := localeTable[language]; ok {
		return localeNames{data: data}
	}
	return localeNames{data: localeTable["en-US"]}
}

func (n localeNames) month(month int, width string) string {
	if month < 1 || month > 12 {
		return itoa(month)
	}
	switch width {
	case "long":
		return n.data.monthsLong[month-1]
	case "narrow":
		return n.data.monthsNarrow[month-1]
	}
	return n.data.monthsShort[month-1]
}

// weekday takes an ISO day of week, where 1 is Monday.
func (n localeNames) weekday(dayOfWeek int, width string) string {
	index := dayOfWeek % 7 // 0 = Sunday, matching the tabulated order
	if index < 0 || index > 6 {
		return ""
	}
	switch width {
	case "long":
		return n.data.weekdaysLong[index]
	case "narrow":
		return n.data.weekdaysNarrow[index]
	}
	return n.data.weekdaysShort[index]
}

func (n localeNames) era(era string, width string) string {
	index := 0
	if era == "bce" || era == "bc" || era == "broc" || era == "bh" {
		index = 1
	}
	switch width {
	case "long":
		return n.data.erasLong[index]
	case "narrow":
		return n.data.erasNarrow[index]
	}
	return n.data.erasShort[index]
}

func (n localeNames) dayPeriod(hour int) string {
	if hour < 12 {
		return n.data.dayPeriods[0]
	}
	return n.data.dayPeriods[1]
}

// dateFieldOrder returns the order in which the locale writes the date fields.
func (n localeNames) dateFieldOrder() []string {
	order := strings.Split(n.data.dateOrder, ",")
	result := make([]string, 0, len(order)+2)
	result = append(result, "weekday")
	result = append(result, order...)
	result = append(result, "era")
	return result
}

// dateSeparator returns the literal that separates two adjacent date fields.
func (n localeNames) dateSeparator(previous, next string, fields map[string]string) string {
	if previous == "weekday" {
		return ", "
	}
	if next == "era" {
		return " "
	}
	monthWidth := fields["month"]
	if monthWidth == "long" || monthWidth == "short" || monthWidth == "narrow" {
		if previous == "month" {
			return " "
		}
		return ", "
	}
	if len(n.data.dateSeparators) > 0 {
		return n.data.dateSeparators[0]
	}
	return "/"
}
