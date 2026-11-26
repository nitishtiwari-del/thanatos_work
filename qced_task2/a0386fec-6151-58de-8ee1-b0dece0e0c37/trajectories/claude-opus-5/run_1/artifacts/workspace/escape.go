package twig

import "strings"

// filterEscape implements the escape filter.
func filterEscape(st *parseState, value jsValue, params []jsValue) jsValue {
	if isNullish(value) || isEmptyString(value) {
		return undefined
	}

	strategy := "html"
	if len(params) > 0 {
		if b, isBool := params[0].(bool); !isBool || !b {
			strategy = toStringValue(params[0])
		}
	}

	switch strategy {
	case "html":
		raw := toStringValue(value)
		raw = strings.ReplaceAll(raw, "&", "&amp;")
		raw = strings.ReplaceAll(raw, "<", "&lt;")
		raw = strings.ReplaceAll(raw, ">", "&gt;")
		raw = strings.ReplaceAll(raw, "\"", "&quot;")
		raw = strings.ReplaceAll(raw, "'", "&#039;")
		return markup(raw, "html")

	case "js":
		raw := toUTF16(toStringValue(value))
		var b strings.Builder
		for _, unit := range raw {
			if isJSSafeUnit(unit) {
				b.WriteByte(byte(unit))
				continue
			}
			switch unit {
			case '\\':
				b.WriteString("\\\\")
			case '/':
				b.WriteString("\\/")
			case 0x08:
				b.WriteString("\\b")
			case 0x0C:
				b.WriteString("\\f")
			case 0x0A:
				b.WriteString("\\n")
			case 0x0D:
				b.WriteString("\\r")
			case 0x09:
				b.WriteString("\\t")
			default:
				b.WriteString(toStringValue(sprintf("\\u%04s", []jsValue{jsToUpperCase(numberToRadixString(uint32(unit), 16))})))
			}
		}
		return markup(b.String(), "js")

	case "css":
		raw := toUTF16(toStringValue(value))
		var b strings.Builder
		for _, unit := range raw {
			if isAlnumUnit(unit) {
				b.WriteByte(byte(unit))
				continue
			}
			b.WriteString("\\" + jsToUpperCase(numberToRadixString(uint32(unit), 16)) + " ")
		}
		return markup(b.String(), "css")

	case "url":
		result := filterURLEncode(st, value, false)
		return markup(result, "url")

	case "html_attr":
		raw := toUTF16(toStringValue(value))
		var b strings.Builder
		for _, unit := range raw {
			switch {
			case isHTMLAttrSafeUnit(unit):
				b.WriteByte(byte(unit))
			case unit == '&':
				b.WriteString("&amp;")
			case unit == '<':
				b.WriteString("&lt;")
			case unit == '>':
				b.WriteString("&gt;")
			case unit == '"':
				b.WriteString("&quot;")
			case unit <= 0x1F && unit != 0x09 && unit != 0x0A && unit != 0x0D:
				b.WriteString("&#xFFFD;")
			case unit < 0x80:
				b.WriteString(toStringValue(sprintf("&#x%02s;", []jsValue{jsToUpperCase(numberToRadixString(uint32(unit), 16))})))
			default:
				b.WriteString(toStringValue(sprintf("&#x%04s;", []jsValue{jsToUpperCase(numberToRadixString(uint32(unit), 16))})))
			}
		}
		return markup(b.String(), "html_attr")
	}

	throwTwig("escape strategy unsupported")
	return nil
}

func isJSSafeUnit(u uint16) bool {
	return (u >= 'a' && u <= 'z') || (u >= 'A' && u <= 'Z') || (u >= '0' && u <= '9') ||
		u == ',' || u == '.' || u == '_'
}

func isAlnumUnit(u uint16) bool {
	return (u >= 'a' && u <= 'z') || (u >= 'A' && u <= 'Z') || (u >= '0' && u <= '9')
}

func isHTMLAttrSafeUnit(u uint16) bool {
	return (u >= 'a' && u <= 'z') || (u >= 'A' && u <= 'Z') || (u >= '0' && u <= '9') ||
		u == ',' || u == '.' || u == '-' || u == '_'
}
