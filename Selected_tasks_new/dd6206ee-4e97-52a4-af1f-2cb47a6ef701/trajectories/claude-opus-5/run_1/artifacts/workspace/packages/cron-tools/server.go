package crontools

import (
	"fmt"
	"strings"
	"time"

	"github.com/basitalisandhu/dev-mcp-servers/internal/jsval"
	"github.com/basitalisandhu/dev-mcp-servers/internal/mcp"
)

// ServerName and ServerVersion identify this server to clients.
const (
	ServerName    = "cron-tools"
	ServerVersion = "0.1.0"
)

const instructions = "Handles 5-field cron expressions in the Vixie cron dialect used by Linux crontab, GitHub Actions and most schedulers: lists (1,15), ranges (1-5), steps (*/10, 1-30/5), " +
	"month and weekday names, 0 or 7 for Sunday, and @hourly/@daily/@weekly/@monthly/@yearly. Seconds fields and Quartz L/W/# are rejected with an explanation. " +
	"parse_cron shows the accepted values per field, explain_cron gives an English sentence, validate_cron lists errors and warnings, next_runs computes upcoming run times in an IANA time zone."

const expressionDesc = "Five space-separated fields (minute hour day-of-month month day-of-week) or a macro such as @daily."

func expressionParam() *mcp.Param {
	return mcp.Str("expression").Len(1, 200).Desc(expressionDesc)
}

var pure = mcp.Annotations{ReadOnly: true, Destructive: false, Idempotent: true, OpenWorld: false}

// NewServer builds the cron-tools MCP server.
func NewServer() *mcp.Server {
	return &mcp.Server{
		Name:         ServerName,
		Version:      ServerVersion,
		Instructions: instructions,
		Tools: []*mcp.Tool{
			{
				Name:  "parse_cron",
				Title: "Parse a cron expression",
				Description: "Parse a 5-field cron expression (or @ macro) and return, for each field, the raw text, whether it is a wildcard, and every value it accepts, plus the normalised expression. " +
					"Returns an error with the offending field when the expression is invalid.",
				Params:      []*mcp.Param{expressionParam()},
				Annotations: pure,
				Handler:     parseCronTool,
			},
			{
				Name:  "explain_cron",
				Title: "Explain a cron expression in English",
				Description: "Translate a 5-field cron expression into one English sentence, for example '*/15 9-17 * * 1-5' becomes 'At every 15th minute past every hour from 9 through 17 on Monday through Friday.' " +
					"When both day fields are restricted the sentence says 'or', matching Vixie cron semantics. Also returns the validation warnings.",
				Params:      []*mcp.Param{expressionParam()},
				Annotations: pure,
				Handler:     explainCronTool,
			},
			{
				Name:  "validate_cron",
				Title: "Validate a cron expression",
				Description: "Check a 5-field cron expression and return valid (boolean), errors (syntax or range problems) and warnings for expressions that parse but behave unexpectedly: " +
					"day-of-month and day-of-week both restricted (OR semantics), days that do not exist in the selected months, 7 used for Sunday, ? spelling, macro expansion.",
				Params:      []*mcp.Param{expressionParam()},
				Annotations: pure,
				Handler:     validateCronTool,
			},
			{
				Name:  "next_runs",
				Title: "List the next runs of a cron expression",
				Description: fmt.Sprintf("Compute the next count (1 to %d, default 5) run times of a 5-field cron expression in an IANA time zone (default UTC), starting strictly after 'from' ", MaxRuns) +
					"(ISO 8601 date-time, default now). Each run is returned in the zone's local time with its UTC offset and in UTC. Daylight-saving transitions follow the zone's rules: " +
					"a wall-clock time skipped by a forward transition is not run that day, and a repeated hour runs twice. Reports when no run exists within ten years.",
				Params: []*mcp.Param{
					expressionParam(),
					mcp.Int("count").Range(1, MaxRuns).Optional(),
					mcp.Str("timezone").Len(1, 64).Optional().Desc("IANA zone such as Europe/Berlin or America/New_York. Default UTC."),
					mcp.Str("from").MaxLen(40).Optional().Desc("ISO 8601 date-time to start after, for example 2026-01-31T09:00:00Z. Default: now."),
				},
				Annotations: pure,
				Handler:     nextRunsTool,
			},
		},
	}
}

func parseCronTool(args mcp.Args) mcp.Result {
	expression := args.Str("expression")
	p, err := ParseCron(expression)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	fields := jsval.NewObj()
	for _, name := range FieldNames {
		f := p.Fields[name]
		fields.Set(name, jsval.O(
			jsval.P("raw", jsval.S(f.Raw)),
			jsval.P("wildcard", jsval.B(f.Wildcard)),
			jsval.P("values", jsval.Numbers(f.Values)),
		))
	}
	macro := jsval.NullValue()
	if p.Macro != "" {
		macro = jsval.S(p.Macro)
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("expression", jsval.S(p.Expression)),
		jsval.P("normalised", jsval.S(p.Normalised)),
		jsval.P("macro", macro),
		jsval.P("fields", fields.Value()),
	))
}

func explainCronTool(args mcp.Args) mcp.Result {
	expression := args.Str("expression")
	v := ValidateCron(expression)
	if !v.Valid {
		return mcp.Fail(strings.Join(v.Errors, "; "))
	}
	explanation, err := ExplainCron(expression)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("expression", jsval.S(expression)),
		jsval.P("normalised", jsval.S(v.Parsed.Normalised)),
		jsval.P("explanation", jsval.S(explanation)),
		jsval.P("warnings", jsval.Strings(v.Warnings)),
	))
}

func validateCronTool(args mcp.Args) mcp.Result {
	expression := args.Str("expression")
	v := ValidateCron(expression)
	normalised := jsval.NullValue()
	if v.Parsed != nil {
		normalised = jsval.S(v.Parsed.Normalised)
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("expression", jsval.S(expression)),
		jsval.P("valid", jsval.B(v.Valid)),
		jsval.P("errors", jsval.Strings(v.Errors)),
		jsval.P("warnings", jsval.Strings(v.Warnings)),
		jsval.P("normalised", normalised),
	))
}

func nextRunsTool(args mcp.Args) mcp.Result {
	expression := args.Str("expression")
	tz := args.StrOr("timezone", "UTC")
	loc, err := loadZone(tz)
	if err != nil {
		return mcp.Failf("%s is not a known IANA time zone.", jsval.Quote(tz))
	}
	fromMs := time.Now().UnixMilli()
	if args.Has("from") {
		parsed, ok := ParseDate(args.Str("from"))
		if !ok {
			return mcp.Failf("%s is not an ISO 8601 date-time.", jsval.Quote(args.Str("from")))
		}
		fromMs = parsed
	}
	v := ValidateCron(expression)
	if !v.Valid || v.Parsed == nil {
		return mcp.Fail(strings.Join(v.Errors, "; "))
	}
	count := args.Int("count", 5)
	runs := NextRuns(v.Parsed, fromMs, loc, count)
	explanation, err := ExplainCron(expression)
	if err != nil {
		return mcp.Fail(err.Error())
	}
	note := jsval.Undef()
	if len(runs) < count {
		if len(runs) == 0 {
			note = jsval.S("No run within ten years of 'from'.")
		} else {
			note = jsval.S(fmt.Sprintf("Only %d run(s) within ten years of 'from'.", len(runs)))
		}
	}
	items := make([]jsval.Value, 0, len(runs))
	for _, ms := range runs {
		items = append(items, jsval.O(
			jsval.P("local", jsval.S(FormatLocal(ms, loc))),
			jsval.P("utc", jsval.S(ISOMillis(ms))),
			jsval.P("weekday", jsval.S(DayName(Local(ms, loc).Weekday))),
		))
	}
	return mcp.JSONResult(jsval.O(
		jsval.P("expression", jsval.S(expression)),
		jsval.P("timezone", jsval.S(tz)),
		jsval.P("from", jsval.S(ISOMillis(fromMs))),
		jsval.P("explanation", jsval.S(explanation)),
		jsval.P("warnings", jsval.Strings(v.Warnings)),
		jsval.P("found", jsval.I(len(runs))),
		jsval.P("note", note),
		jsval.P("runs", jsval.A(items...)),
	))
}
