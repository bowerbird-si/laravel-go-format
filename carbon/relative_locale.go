package carbon

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type relativeData struct {
	units      map[string]*localeTable
	join       [2]string
	directions [4]relativeDirection
	lastOnly   [4]bool
	special    [5]string
}
type relativeDirection struct {
	callback bool
	text     string
}

var directionNames = [...]string{"ago", "from_now", "before", "after"}

func renderHuman(d humanDifference, o HumanOptions) (string, error) {
	data := getLocale(o.Locale).relative
	direction := -1
	clock := d.syntax == DiffRelativeToNow
	if d.syntax != DiffAbsolute {
		direction = 2
		if clock {
			direction = 0
		}
		if d.future {
			direction++
		}
	}
	special := ""
	first := d.parts[0]
	if clock && d.empty && o.Flags&JustNow != 0 {
		special = data.special[0]
	} else if clock && o.Parts == 1 && !o.Short && first.unit == 3 {
		i := 0
		if first.count == 1 && o.Flags&OneDayWords != 0 {
			i = 1
		}
		if first.count == 2 && o.Flags&TwoDayWords != 0 {
			i = 3
		}
		if i != 0 {
			if d.future {
				i++
			}
			special = data.special[i]
		}
	}
	glue := [2]string{" ", " "}
	if data.join[0] == "" {
		glue = [2]string{}
	}
	if o.Join {
		glue = data.join
	}
	if o.Glue != nil {
		glue = *o.Glue
	}
	if o.JoinFunc != nil {
		glue = [2]string{" ", " "}
	}
	space := ""
	if glue[0] == " " {
		space = " "
	}
	if special != "" {
		return strings.ReplaceAll(special, ":optional-space", space), nil
	}
	translate := func(key string, n int64, dir int) (string, bool, error) {
		var table *localeTable
		if dir >= 0 {
			table = data.units[key+"_"+directionNames[dir]]
		}
		if table == nil {
			table = data.units[key]
		}
		if table == nil {
			return "", false, nil
		}
		p := table.at(n)
		if p == "\ufffe" {
			return "", false, missingTranslation(o.Locale, key, n)
		}
		return strings.NewReplacer(":number", strconv.FormatInt(n, 10), ":optional-space", space).Replace(p), true, nil
	}
	key := func(unit int) string {
		if o.Short {
			return humanShort[unit]
		}
		return string(intervalUnits[unit])
	}
	labels := make([]string, 0, len(d.parts))
	for i, part := range d.parts {
		k := key(part.unit)
		var s string
		var ok bool
		var e error
		dir := direction
		if dir >= 0 && data.lastOnly[dir] && i+1 != len(d.parts) {
			dir = -1
		}
		switch {
		case d.empty:
			s, ok, e = translate(k, part.count, -1)
		case o.Short:
			s, ok, e = translate(k, part.count, dir)
		case o.Article:
			s, ok, e = translate("a_"+k, part.count, dir)
		}
		if e != nil {
			return "", e
		}
		if !ok && !d.empty {
			k = string(intervalUnits[part.unit])
			s, ok, e = translate(k, part.count, dir)
			if e != nil {
				return "", e
			}
		}
		if !ok {
			s = k
		}
		labels = append(labels, s)
	}
	time := labels[len(labels)-1]
	if o.JoinFunc != nil {
		time = o.JoinFunc(labels)
	} else if len(labels) > 1 {
		time = strings.Join(labels[:len(labels)-1], glue[0]) + glue[1] + time
	}
	if direction < 0 {
		return time, nil
	}
	if o.Parts == 1 {
		k := key(first.unit)
		var s string
		var ok bool
		var e error
		if o.Article {
			s, ok, e = translate("a_"+k, first.count, direction)
			if e != nil {
				return "", e
			}
		}
		if !ok {
			s, ok, e = translate(k, first.count, direction)
			if e != nil {
				return "", e
			}
		}
		if ok {
			time = s
		}
	}
	rule := data.directions[direction]
	if rule.callback {
		return relativeCallback(rule.text, direction, time), nil
	}
	return strings.NewReplacer(":time", time, ":optional-space", space).Replace(rule.text), nil
}

var czechPlural = [3]*regexp.Regexp{regexp.MustCompile(`hodiny?(\W|$)`), regexp.MustCompile(`minuty?(\W|$)`), regexp.MustCompile(`sekundy?(\W|$)`)}

func relativeCallback(lang string, dir int, text string) string {
	replace := func(pairs ...string) string { return replaceLongest(text, pairs...) }
	switch lang {
	case "cs":
		if dir%2 == 1 {
			return "za " + replace("hodina", "hodinu", "minuta", "minutu", "sekunda", "sekundu")
		}
		text = replace("hodina", "hodinou", "minuta", "minutou", "sekunda", "sekundou")
		for i, r := range czechPlural {
			text = r.ReplaceAllString(text, [3]string{"hodinami${1}", "minutami${1}", "sekundami${1}"}[i])
		}
		return "před " + text
	case "sk":
		if dir == 1 {
			return "o " + replace("hodina", "hodinu", "minúta", "minútu", "sekunda", "sekundu")
		}
		return "pred " + slovakPast(text)
	case "ru":
		text = replace("неделя", "неделю", "секунда", "секунду", "минута", "минуту")
		return [4]string{text + " назад", "через " + text, text + " до", text + " после"}[dir]
	case "pl":
		return "za " + replace("godzina", "godzinę", "minuta", "minutę", "sekunda", "sekundę")
	case "it":
		if len(text) > 1 && text[0] >= '0' && text[0] <= '9' {
			return "tra " + text
		}
		return "in " + text
	case "gl":
		if strings.HasPrefix(text, "un") {
			return "n" + text
		}
		return "en " + text
	case "tk_TM":
		return text + [4]string{" ozal", " soňra", " öň", " soň"}[dir]
	case "cv":
		if strings.HasSuffix(text, "сехет") {
			return text + "рен"
		}
		if strings.Contains(text, "ҫул") {
			return text + "тан"
		}
		return text + "ран"
	case "si":
		for _, s := range strings.Split(text, "දින ")[1:] {
			if len(s) > 0 && s[0] >= '0' && s[0] <= '9' {
				return text + " න්"
			}
		}
		return text + " කින්"
	case "tlh":
		out, suffix := "", ""
		if dir == 0 {
			out, suffix = replace("jaj", "Hu’", "jar", "wen", "DIS", "ben"), " ret"
		} else {
			out, suffix = replace("jaj", "leS", "jar", "waQ", "DIS", "nem"), " pIq"
		}
		if out == text {
			return text + suffix
		}
		return out
	case "ka":
		nom := [7]string{"წელი", "თვე", "კვირა", "დღე", "საათი", "წუთი", "წამი"}
		inf := [7]string{"წლის", "თვის", "კვირის", "დღის", "საათის", "წუთის", "წამის"}
		if dir == 1 {
			inf = [7]string{"წელიწადში", "თვეში", "კვირაში", "დღეში", "საათში", "წუთში", "წამში"}
		} else if dir == 2 {
			inf = [7]string{"წლით", "თვით", "კვირით", "დღით", "საათით", "წუთით", "წამით"}
		}
		a, b := []string{}, []string{}
		for i, n := range nom {
			a = append(a, inf[i], n)
			b = append(b, n, inf[i])
		}
		text = replace(a...)
		return replace(b...) + [4]string{" წინ", "", " ადრე", " შემდეგ"}[dir]
	case "lv":
		out := replace("gads", "gada", "gadi", "gadiem", "gadu", "gadiem", "mēnesis", "mēneša", "mēneši", "mēnešiem", "mēnešu", "mēnešiem", "nedēļa", "nedēļas", "nedēļas", "nedēļām", "nedēļu", "nedēļām", "diena", "dienas", "dienas", "dienām", "dienu", "dienām", "stunda", "stundas", "stundas", "stundām", "stundu", "stundām", "minūte", "minūtes", "minūtes", "minūtēm", "minūšu", "minūtēm", "sekunde", "sekundes", "sekundes", "sekundēm", "sekunžu", "sekundēm")
		if dir == 0 {
			return "pirms " + out
		}
		return "pēc " + out
	}
	return text
}

func replaceLongest(text string, pairs ...string) string {
	mapping := make([][2]string, len(pairs)/2)
	for i := range mapping {
		mapping[i] = [2]string{pairs[2*i], pairs[2*i+1]}
	}
	sort.SliceStable(mapping, func(i, j int) bool { return len(mapping[i][0]) > len(mapping[j][0]) })
	for i, p := range mapping {
		pairs[2*i], pairs[2*i+1] = p[0], p[1]
	}
	return strings.NewReplacer(pairs...).Replace(text)
}

var slovakDeclensions = []struct {
	words       *regexp.Regexp
	unicode     bool
	replacement string
}{
	{regexp.MustCompile(`hodina`), false, "hodinou"},
	{regexp.MustCompile(`minúta`), false, "minútou"},
	{regexp.MustCompile(`sekunda`), false, "sekundou"},
	{regexp.MustCompile(`deň`), true, "dňom"},
	{regexp.MustCompile(`týždeň`), true, "týždňom"},
	{regexp.MustCompile(`mesiac`), false, "mesiacom"},
	{regexp.MustCompile(`rok`), false, "rokom"},
	{regexp.MustCompile(`hodiny|hodín`), false, "hodinami"},
	{regexp.MustCompile(`minúty|minút`), false, "minútami"},
	{regexp.MustCompile(`sekundy|sekúnd`), false, "sekundami"},
	{regexp.MustCompile(`dni`), false, "dňami"},
	{regexp.MustCompile(`dní`), true, "dňami"},
	{regexp.MustCompile(`týždne|týždňov`), false, "týždňami"},
	{regexp.MustCompile(`mesiace|mesiacov`), false, "mesiacmi"},
	{regexp.MustCompile(`roky|rokov`), false, "rokmi"},
}

func slovakPast(text string) string {
	for _, r := range slovakDeclensions {
		w := func(c rune) bool {
			if r.unicode {
				return c == '_' || unicode.IsLetter(c) || unicode.IsDigit(c)
			}
			return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
		}
		var b strings.Builder
		last := 0
		for _, m := range r.words.FindAllStringIndex(text, -1) {
			prev, _ := utf8.DecodeLastRuneInString(text[:m[0]])
			first, _ := utf8.DecodeRuneInString(text[m[0]:m[1]])
			end, _ := utf8.DecodeLastRuneInString(text[m[0]:m[1]])
			next, _ := utf8.DecodeRuneInString(text[m[1]:])
			if w(prev) == w(first) || w(end) == w(next) {
				continue
			}
			b.WriteString(text[last:m[0]])
			b.WriteString(r.replacement)
			last = m[1]
		}
		if last != 0 {
			b.WriteString(text[last:])
			text = b.String()
		}
	}
	return text
}
