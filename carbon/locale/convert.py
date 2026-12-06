#!/usr/bin/env python3
"""Convert the sibling port's exported Carbon tables without changing values.

From carbon/, run:
    python3 locale/convert.py ../../laravel-rust-format/crates/core/src/carbon/locale
    gofmt -w locale_data*.go
"""
import re
import sys
from pathlib import Path

source = Path(sys.argv[1])
target = Path(__file__).resolve().parent.parent

def translate(segment, prefix):
    for rust, go in [
        ("&LocaleData", "&localeData"),
        ("&RelativeData", "&relativeData"),
        ("&Table", "&localeTable"),
        ("ContextRule::", "context"),
        ("CalendarWeek::", "calendarWeek"),
        ("Names {", "{"),
        ("CalendarFormat {", "{"),
        ("Era {", "{"),
    ]:
        segment = segment.replace(rust, go)
    segment = re.sub(r'(patterns|standalone|contextual|genitive): &\[', r'\1: []string{', segment)
    segment = re.sub(r'indices: &\[', 'indices: []uint16{', segment)
    segment = re.sub(r'eras: &\[', 'eras: []era{', segment)
    segment = re.sub(r'units: &\[', 'units: map[string]*localeTable{', segment)
    for field, go in [('join','[2]string'), ('directions','[4]relativeDirection'), ('last_only','[4]bool'),
                      ('special','[5]string'), ('week','[2]int'), ('alt_powers','[3]string'), ('label','[3]string')]:
        segment = re.sub(r'\b'+field+r': \[', field+': '+go+'{', segment)
    segment = re.sub(r'RelativeDirection::(Pattern|Callback)\(', lambda m: '{'+('false' if m[1]=='Pattern' else 'true')+', ', segment)
    segment = segment.replace('(', '{').replace(')', '}')
    segment = segment.replace(']', '}')
    segment = segment.replace('map[string}', 'map[string]')
    # Restore Go array type delimiters after replacing Rust literals' closers.
    segment = re.sub(r'\[(\d*)\}(?=[A-Za-z*\[])', r'[\1]', segment)
    segment = re.sub(r'\b([A-Z]+(?:_[A-Z]+)*_\d+)\b', lambda m:prefix+m[1].title().replace('_',''), segment)
    for old,new in [('alt_numbers','altNumbers'),('alt_powers','altPowers'),('last_only','lastOnly'),('since_year','sinceYear')]:
        segment = segment.replace(old,new)
    return segment.replace(';','')

def lex(line, prefix):
    pieces = re.split(r'("(?:[^"\\]|\\.)*")', line)
    return ''.join(translate(p, prefix) if i % 2 == 0 else re.sub(r'\\u\{([0-9a-fA-F]+)\}', lambda m: '\\U'+m[1].zfill(8), p) for i,p in enumerate(pieces))

for ext in ('', '_all'):
    src = (source / ('data'+ext+'.rs')).read_text()
    prefix = 'regional' if ext else 'core'
    header = src.split('\n\n',1)[0].splitlines()
    header[0] = '// Code generated from the Carbon 3.15.1 locale tables. DO NOT EDIT.'
    out = (['//go:build carbon_locale_all','','package carbon',''] if ext else ['package carbon','']) + header
    out.extend(['',f'var {prefix}Locales = map[string]*localeData{{'])
    for name,value in re.findall(r'^    \(("(?:[^"\\]|\\.)*"), (LOCALE_\d+)\),$',src,re.M):
        out.append(f'{name}: {prefix}{value.title().replace("_","")},')
    out.append('}')
    for line in src.splitlines():
        m = re.fullmatch(r'static (\w+): (.*?) = (.*);',line)
        if not m:
            continue
        name, typ, value = m.groups()
        types = {
            '&[&Table; 6]': '[6]*localeTable',
            '&[&str; 10]': '[10]string',
            '&[&str]': '[]string',
            '&[Names; 5]': '[5]localeNames',
            '&[CalendarFormat; 6]': '[6]calendarFormat',
        }
        if typ == '&RelativeData':
            value = re.sub(r'\(("(?:[^"\\]|\\.)*"), (RELATIVE_\d+)\)',r'\1: \2',value)
        if typ == '&[&[(u16, &str)]; 2]':
            parts=re.findall(r'&\[(\(.*?\))\]', value)
            assert len(parts)==2,(name,value)
            def meridiem(part):
                return re.sub(r'\((\d+), ("(?:[^"\\]|\\.)*")\)',r'{\1, \2}',part)
            value='[2][]meridiemChange{'+','.join('{'+lex(meridiem(part),prefix)+'}' for part in parts)+'}'
        elif typ in types:
            value = types[typ]+'{'+lex(value[2:-1],prefix)+'}'
        else:
            value=lex(value,prefix)
        out.append('var '+prefix+name.title().replace('_','')+' = '+value)
    if ext:
        out.append('func init() { extendedLocales = regionalLocales }')
    (target/('locale_data'+ext+'.go')).write_text('\n'.join(out)+'\n')
