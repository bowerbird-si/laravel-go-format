package carbon

// Prefix recognizers use longest-match precedence for ambiguous PHP date tokens.
// The boundary group consumes lookahead characters for RE2 without returning them as part of the token.
var (
	dashDatePatterns = compilePatterns(
		`^(?<year>[+-]\d{4,19}|\d{3,4})-(?<month>\d{1,2})-(?<day>\d{1,2})(?<boundary>\D|$)`,
	)
	monthDayPatterns = compilePatterns(
		`(?i)^(?<month>[a-z]+)[ .\t]*(?<day>\d{1,2})(?:st|nd|rd|th)?(?<boundary>[^\d:t]|$)`,
	)
	yearPatterns = compilePatterns(
		`^(?<year>[+-]\d{5,19}|\d{4})(?<boundary>[^\d:-]|$)`,
	)
	epochPatterns = compilePatterns(
		`^@(?<epoch>-?\d+)(?:\.(?<fraction>\d{1,6}))?(?<boundary>[^\d.]|$)`,
	)
	exifPatterns = compilePatterns(
		`^(?<year>\d{4}):(?<month>\d{2}):(?<day>\d{2}) (?<hour>\d{2}):(?<minute>\d{2}):(?<second>\d{2})(?<boundary>[^\d.]|$)`,
	)
	calendarPatterns = compilePatterns(
		`^(?<year>\d{4})(?<month>\d{2})(?<day>\d{2})(?<boundary>\D|$)`,
		`^(?<year>\d{4})-?W(?<week>0[1-9]|[1-4]\d|5[0-3])(?:-?(?<isoday>[0-7]))?(?<boundary>\D|$)`,
		`^(?<year>\d{4})\.?(?<ordinal>\d{3})(?<boundary>\D|$)`,
		`^(?<year>\d{4})/(?<month>\d{1,2})/(?<day>\d{1,2})(?<boundary>\D|$)`,
		`^(?<day>\d{1,2})[.\t-](?<month>\d{1,2})[.-](?<year>\d{4})(?<boundary>\D|$)`,
		`^(?<year>\d{1,2})-(?<month>\d{1,2})-(?<day>\d{1,2})(?<boundary>\D|$)`,
		`^(?<day>\d{1,2})[.\t](?<month>\d{1,2})\.(?<year>\d{2})(?<boundary>\D|$)`,
		`^(?<month>\d{1,2})/(?<day>\d{1,2})(?:st|nd|rd|th)?/(?<year>\d{1,4})(?<boundary>\D|$)`,
		`^(?<month>\d{1,2})/(?<day>\d{1,2})(?:st|nd|rd|th)?(?<boundary>[^\d/]|$)`,
		`^(?<year>\d{4})-(?<month>\d{1,2})(?<boundary>[^\d-]|$)`,
		`(?i)^(?<day>\d{1,2})(?:st|nd|rd|th)?/(?<month>[a-z]+)/(?<year>\d{4}):(?<boundary>\d)`,
		`(?i)^(?<day>\d{1,2})(?:st|nd|rd|th)?[ \t.-]*(?<month>[a-z]+)[ \t.-]*(?<year>\d{1,4})(?<boundary>[^\d:]|$)`,
		`(?i)^(?<month>[a-z]+)[ .\t-]*(?<day>\d{2})-(?<year>\d{1,4})(?<boundary>\D|$)`,
		`(?i)^(?<year>\d{1,4})-(?<month>[a-z]+)-(?<day>\d{2})(?<boundary>\D|$)`,
		`(?i)^(?<month>[a-z]+)[ .\t-]*(?<day>\d{1,2})(?:st|nd|rd|th)?[,. \t]+(?<year>\d{1,4})(?<boundary>[^\d:.]|\.(?:\D|$)|$)`,
		`(?i)^(?<month>[a-z]+)[ .\t-]*(?<year>\d{4})(?<boundary>[^\d:]|$)`,
		`(?i)^(?<year>\d{4})[ .\t-]*(?<month>[a-z]+)(?<boundary>[^a-z]|$)`,
		`(?i)^(?<day>\d{1,2})(?:st|nd|rd|th)?[ .\t-]*(?<month>[a-z]+)(?<boundary>[^a-z]|$)`,
		`(?i)^(?<month>[a-z]+)(?<boundary>[^a-z]|$)`,
	)
	clockPatterns = compilePatterns(
		`(?i)^(?<hour>\d{1,2}):(?<minute>\d{2}):(?<second>\d{2})[.:](?<fraction>\d+)[ \t]*(?<meridiem>[ap]\.?m\.?)(?<boundary>[^a-z]|$)`,
		`(?i)^(?<hour>\d{1,2})(?:[.:](?<minute>\d{2})(?:[.:](?<second>\d{2}))?)?[ \t]*(?<meridiem>[ap]\.?m\.?)(?<boundary>[^a-z]|$)`,
		`(?i)^t?(?<hour>\d{1,2}):(?<minute>\d{1,2})(?:[.:](?<second>\d{1,2})(?:\.(?<fraction>\d+))?)?(?<boundary>\D|$)`,
		`(?i)^t?(?<hour>\d{1,2})\.(?<minute>\d{1,2})(?:[.:](?<second>\d{1,2})(?:\.(?<fraction>\d+))?)?(?<boundary>\D|$)`,
		`(?i)^t?(?<hour>\d{2})(?<minute>\d{2})(?<second>\d{2})(?<boundary>\D|$)`,
		`(?i)^t?(?<hour>\d{2})(?<minute>\d{2})(?<boundary>\D|$)`,
		`(?i)^t(?<hour>\d{2})(?<boundary>\D|$)`,
	)
	relativePatterns = compilePatterns(
		`(?i)^(?<pos>front|back)[ \t]+of[ \t]+(?<hour>\d{1,2})[ \t]*(?<meridiem>[ap]\.?m\.?)(?<boundary>[^a-z\d]|$)`,
		`(?i)^(?<pos>front|back)[ \t]+of[ \t]+(?<hour>\d{1,2})(?<boundary>\D|$)`,
		`(?i)^(?<amount>[a-z]+)[ \t]+(?<target>[a-z]+)[ \t]+(?<of>of)(?<boundary>[^a-z]|$)`,
		`(?i)^(?<amount>[+-]?[ \t]*\d+)[ \t]*(?<target>[a-zµ]+)(?<boundary>[^a-zµ]|$)`,
		`(?i)^(?<amount>[a-z]+)[ \t]+(?<target>[a-zµ]+)(?<boundary>[^a-zµ]|$)`,
		`(?i)^(?<target>[a-z]+)(?<boundary>[^a-z]|$)`,
	)
	zonePatterns = compilePatterns(
		`^(?<zone>(?:GMT)?[+-](?:\d{1,2}(?::\d{2}){1,2}|\d{1,6}))(?<boundary>[^\d:]|$)`,
		`(?i)^\(?(?<zone>[a-z]{1,6})\)?`,
		`^(?<zone>[A-Z][a-z]+/[A-Za-z0-9_/]+(?:-[A-Za-z][A-Za-z0-9_/]*)*)`,
	)
	unknownZonePatterns = compilePatterns(
		`(?i)^[a-z]{1,6}`,
	)
)
