// Package crontools also hosts the MCP server wiring for cron-tools: the four
// tools the TypeScript server exposes, with the same results.
package crontools

import (
	"strconv"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsdate"
	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcpserver"
)

// ServerName and ServerVersion are the identity the server reports.
const (
	ServerName    = "cron-tools"
	ServerVersion = "0.1.0"
)

const instructions = "Handles 5-field cron expressions in the Vixie cron dialect used by Linux crontab, GitHub Actions and most schedulers: lists (1,15), ranges (1-5), steps (*/10, 1-30/5), " +
	"month and weekday names, 0 or 7 for Sunday, and @hourly/@daily/@weekly/@monthly/@yearly. Seconds fields and Quartz L/W/# are rejected with an explanation. " +
	"parse_cron shows the accepted values per field, explain_cron gives an English sentence, validate_cron lists errors and warnings, next_runs computes upcoming run times in an IANA time zone."

// jsonResult renders a value like the original's JSON.stringify(value, null, 1).
func jsonResult(value jsval.Value) mcpserver.CallToolResult {
	text, err := jsval.Stringify(value, 1)
	if err != nil {
		return mcpserver.CallToolResult{Text: err.Error(), IsError: true}
	}
	return mcpserver.CallToolResult{Text: text}
}

// failResult is the original's fail() helper.
func failResult(message string) mcpserver.CallToolResult {
	return mcpserver.CallToolResult{Text: message, IsError: true}
}

// NewServer wires the four tools, in the order the original registers them.
func NewServer() *mcpserver.Server {
	server := mcpserver.New(ServerName, ServerVersion, instructions)

	expressionSchema := mcpserver.String().Min(1).Max(200).
		Describe("Five space-separated fields (minute hour day-of-month month day-of-week) or a macro such as @daily.")
	pure := jsval.NewObj()
	pure.Set("readOnlyHint", true)
	pure.Set("destructiveHint", false)
	pure.Set("idempotentHint", true)
	pure.Set("openWorldHint", false)

	server.RegisterTool(&mcpserver.Tool{
		Name:  "parse_cron",
		Title: "Parse a cron expression",
		Description: "Parse a 5-field cron expression (or @ macro) and return, for each field, the raw text, whether it is a wildcard, and every value it accepts, plus the normalised expression. " +
			"Returns an error with the offending field when the expression is invalid.",
		Schema:      mcpserver.Object(mcpserver.Field{Name: "expression", Schema: expressionSchema}),
		Annotations: pure,
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			expression, _ := args.GetString("expression")
			p, err := ParseCron(expression)
			if err != nil {
				return failResult(err.Error()), nil
			}
			fields := jsval.NewObj()
			for _, name := range FieldNames {
				f := p.Fields[name]
				field := jsval.NewObj()
				field.Set("raw", f.Raw)
				field.Set("wildcard", f.Wildcard)
				values := &jsval.Arr{}
				for _, v := range f.Values {
					values.Append(float64(v))
				}
				field.Set("values", values)
				fields.Set(name, field)
			}
			result := jsval.NewObj()
			result.Set("expression", p.Expression)
			result.Set("normalised", p.Normalised)
			macro := jsval.Value(nil)
			if p.Macro != "" {
				macro = p.Macro
			}
			result.Set("macro", macro)
			result.Set("fields", fields)
			return jsonResult(result), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "explain_cron",
		Title: "Explain a cron expression in English",
		Description: "Translate a 5-field cron expression into one English sentence, for example '*/15 9-17 * * 1-5' becomes 'At every 15th minute past every hour from 9 through 17 on Monday through Friday.' " +
			"When both day fields are restricted the sentence says 'or', matching Vixie cron semantics. Also returns the validation warnings.",
		Schema:      mcpserver.Object(mcpserver.Field{Name: "expression", Schema: expressionSchema}),
		Annotations: pure,
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			expression, _ := args.GetString("expression")
			v := ValidateCron(expression)
			if !v.Valid {
				return failResult(joinStrings(v.Errors, "; ")), nil
			}
			explanation, err := ExplainCron(expression)
			if err != nil {
				return failResult(err.Error()), nil
			}
			result := jsval.NewObj()
			result.Set("expression", expression)
			result.Set("normalised", v.Parsed.Normalised)
			result.Set("explanation", explanation)
			result.Set("warnings", stringArr(v.Warnings))
			return jsonResult(result), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "validate_cron",
		Title: "Validate a cron expression",
		Description: "Check a 5-field cron expression and return valid (boolean), errors (syntax or range problems) and warnings for expressions that parse but behave unexpectedly: " +
			"day-of-month and day-of-week both restricted (OR semantics), days that do not exist in the selected months, 7 used for Sunday, ? spelling, macro expansion.",
		Schema:      mcpserver.Object(mcpserver.Field{Name: "expression", Schema: expressionSchema}),
		Annotations: pure,
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			expression, _ := args.GetString("expression")
			v := ValidateCron(expression)
			result := jsval.NewObj()
			result.Set("expression", expression)
			result.Set("valid", v.Valid)
			result.Set("errors", stringArr(v.Errors))
			result.Set("warnings", stringArr(v.Warnings))
			normalised := jsval.Value(nil)
			if v.Parsed != nil {
				normalised = v.Parsed.Normalised
			}
			result.Set("normalised", normalised)
			return jsonResult(result), nil
		},
	})

	server.RegisterTool(&mcpserver.Tool{
		Name:  "next_runs",
		Title: "List the next runs of a cron expression",
		Description: "Compute the next count (1 to " + strconv.Itoa(MaxRuns) + ", default 5) run times of a 5-field cron expression in an IANA time zone (default UTC), starting strictly after 'from' " +
			"(ISO 8601 date-time, default now). Each run is returned in the zone's local time with its UTC offset and in UTC. Daylight-saving transitions follow the zone's rules: " +
			"a wall-clock time skipped by a forward transition is not run that day, and a repeated hour runs twice. Reports when no run exists within ten years.",
		Schema: mcpserver.Object(
			mcpserver.Field{Name: "expression", Schema: expressionSchema},
			mcpserver.Field{Name: "count", Schema: mcpserver.Number().Int().Min(1).Max(MaxRuns).Optional()},
			mcpserver.Field{Name: "timezone", Schema: mcpserver.String().Min(1).Max(64).Optional().Describe("IANA zone such as Europe/Berlin or America/New_York. Default UTC.")},
			mcpserver.Field{Name: "from", Schema: mcpserver.String().Max(40).Optional().Describe("ISO 8601 date-time to start after, for example 2026-01-31T09:00:00Z. Default: now.")},
		),
		Annotations: pure,
		Handler: func(args *jsval.Obj) (mcpserver.CallToolResult, error) {
			expression, _ := args.GetString("expression")
			zone := "UTC"
			if tz, ok := args.GetString("timezone"); ok {
				zone = tz
			}
			if !IsValidTimeZone(zone) {
				return failResult(jsval.MustStringify(zone, 0) + " is not a known IANA time zone."), nil
			}
			fromMS := time.Now().UnixMilli()
			if from, ok := args.GetString("from"); ok {
				parsed, valid := jsdate.Parse(from)
				if !valid {
					return failResult(jsval.MustStringify(from, 0) + " is not an ISO 8601 date-time."), nil
				}
				fromMS = parsed
			}
			v := ValidateCron(expression)
			if !v.Valid || v.Parsed == nil {
				return failResult(joinStrings(v.Errors, "; ")), nil
			}
			n := 5
			if count, ok := args.GetNumber("count"); ok {
				n = int(count)
			}
			runs := NextRuns(v.Parsed, fromMS, zone, n)
			result := jsval.NewObj()
			result.Set("expression", expression)
			result.Set("timezone", zone)
			result.Set("from", jsdate.ToISOString(fromMS))
			explanation, err := ExplainCron(expression)
			if err != nil {
				return failResult(err.Error()), nil
			}
			result.Set("explanation", explanation)
			result.Set("warnings", stringArr(v.Warnings))
			result.Set("found", float64(len(runs)))
			if len(runs) < n {
				if len(runs) == 0 {
					result.Set("note", "No run within ten years of 'from'.")
				} else {
					result.Set("note", "Only "+strconv.Itoa(len(runs))+" run(s) within ten years of 'from'.")
				}
			}
			runsArr := &jsval.Arr{}
			for _, ms := range runs {
				parts, _ := LocalParts(ms, zone)
				local, _ := FormatLocal(ms, zone)
				run := jsval.NewObj()
				run.Set("local", local)
				run.Set("utc", jsdate.ToISOString(ms))
				run.Set("weekday", dayNameOf(parts.Weekday))
				runsArr.Append(run)
			}
			result.Set("runs", runsArr)
			return jsonResult(result), nil
		},
	})

	return server
}

func dayNameOf(weekday int) string {
	if weekday < 0 || weekday >= len(dayNames) {
		return "undefined"
	}
	return dayNames[weekday]
}

func stringArr(items []string) *jsval.Arr {
	arr := &jsval.Arr{}
	for _, s := range items {
		arr.Append(s)
	}
	return arr
}

func joinStrings(items []string, sep string) string {
	out := ""
	for i, s := range items {
		if i > 0 {
			out += sep
		}
		out += s
	}
	return out
}
