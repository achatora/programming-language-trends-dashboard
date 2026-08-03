#!/usr/bin/env python3

from __future__ import annotations

import csv
import datetime as dt
import html
import io
import math
import os
import re
import sys
from collections import defaultdict
from pathlib import Path
from typing import Iterable
from urllib.error import HTTPError
from urllib.request import Request, urlopen


ROOT = Path(__file__).resolve().parents[1]
DATA_DIR = ROOT / "data"
RAW_DIR = DATA_DIR / "raw"
DOCS_DIR = ROOT / "docs"
DATASET_STATUS_PATH = DOCS_DIR / "dataset-status.md"

USER_AGENT = "Mozilla/5.0 (compatible; CodexDatasetPrep/1.0; +https://openai.com)"

STACK_OVERFLOW_URLS = {
    2015: "https://survey.stackoverflow.co/2015?hc_location=ufi",
    2016: "https://survey.stackoverflow.co/2016",
    2017: "https://survey.stackoverflow.co/2017",
    2018: "https://survey.stackoverflow.co/2018",
    2019: "https://survey.stackoverflow.co/2019",
    2020: "https://survey.stackoverflow.co/2020",
    2021: "https://survey.stackoverflow.co/2021",
    2022: "https://survey.stackoverflow.co/2022",
    2023: "https://survey.stackoverflow.co/2023",
    2024: "https://survey.stackoverflow.co/2024/technology",
}

REDMONK_URLS = {
    2015: "https://redmonk.com/sogrady/2015/01/14/language-rankings-1-15/",
    2016: "https://redmonk.com/sogrady/2016/02/19/language-rankings-1-16/",
    2017: "https://redmonk.com/sogrady/2017/03/17/language-rankings-1-17/",
    2018: "https://redmonk.com/sogrady/2018/03/07/language-rankings-1-18/",
    2019: "https://redmonk.com/sogrady/2019/03/20/language-rankings-1-19/",
    2020: "https://redmonk.com/sogrady/2020/02/28/language-rankings-1-20/",
    2021: "https://redmonk.com/sogrady/2021/03/01/language-rankings-1-21/",
    2022: "https://redmonk.com/sogrady/2022/03/28/language-rankings-1-22/",
    2023: "https://redmonk.com/sogrady/2023/05/16/language-rankings-1-23/",
    2024: "https://redmonk.com/sogrady/2024/03/08/language-rankings-1-24/",
}

GITHUB_2019_OCTOVERSE_URL = "https://octoverse.github.com/2019/"
GITHUB_INNOVATION_GRAPH_URL = "https://raw.githubusercontent.com/github/innovationgraph/main/data/languages.csv"

JOB_POSTINGS_URL = (
    "https://media.githubusercontent.com/media/Ryungje/DATA607/refs/heads/main/"
    "Project%203/LinkedIn%20Job%20Postings/postings.csv"
)

TIOBE_PAGE_SLUGS = {
    "Assembly Language": "assembly-language",
    "C": "c",
    "C#": "c-sharp",
    "C++": "c-plus-plus",
    "COBOL": "cobol",
    "Dart": "dart",
    "Delphi/Object Pascal": "delphi-object-pascal",
    "Fortran": "fortran",
    "Go": "go",
    "Java": "java",
    "JavaScript": "javascript",
    "Julia": "julia",
    "Kotlin": "kotlin",
    "Lua": "lua",
    "MATLAB": "matlab",
    "Objective-C": "objective-c",
    "Perl": "perl",
    "PHP": "php",
    "PowerShell": "powershell",
    "Python": "python",
    "R": "r",
    "Ruby": "ruby",
    "Rust": "rust",
    "Scala": "scala",
    "Scratch": "scratch",
    "SQL": "sql",
    "Swift": "swift",
    "TypeScript": "typescript",
    "Visual Basic": "visual-basic",
}

LANGUAGE_ALIASES = {
    "assembly": "Assembly Language",
    "assembly language": "Assembly Language",
    "bash/shell": "Shell",
    "bash/shell/powershell": "Shell",
    "bash/shell (all shells)": "Shell",
    "c": "C",
    "c#": "C#",
    "c++": "C++",
    "classic visual basic": "Visual Basic",
    "cobol": "COBOL",
    "css": "CSS",
    "dart": "Dart",
    "delphi": "Delphi/Object Pascal",
    "delphi/object pascal": "Delphi/Object Pascal",
    "delphi/object pascal (deprecated)": "Delphi/Object Pascal",
    "fortran": "Fortran",
    "go": "Go",
    "golang": "Go",
    "groovy": "Groovy",
    "hcl": "HCL",
    "html/css": "HTML/CSS",
    "java": "Java",
    "javascript": "JavaScript",
    "javascript / typescript": "TypeScript",
    "julia": "Julia",
    "jupyter notebook": "Jupyter Notebook",
    "kotlin": "Kotlin",
    "lua": "Lua",
    "matlab": "MATLAB",
    "objective c": "Objective-C",
    "objective-c": "Objective-C",
    "perl": "Perl",
    "php": "PHP",
    "pl/sql": "PL/SQL",
    "powershell": "PowerShell",
    "prolog": "Prolog",
    "python": "Python",
    "r": "R",
    "ruby": "Ruby",
    "rust": "Rust",
    "scala": "Scala",
    "scratch": "Scratch",
    "shell": "Shell",
    "sql": "SQL",
    "swift": "Swift",
    "transact-sql": "Transact-SQL",
    "typescript": "TypeScript",
    "vb.net": "Visual Basic",
    "visual basic": "Visual Basic",
    "visual basic (.net)": "Visual Basic",
}

LANGUAGE_CATEGORIES = {
    "Assembly Language": "Systems",
    "C": "Systems",
    "C#": "Enterprise",
    "C++": "Systems",
    "COBOL": "Legacy",
    "CSS": "Markup",
    "Dart": "Mobile",
    "Delphi/Object Pascal": "Legacy",
    "Fortran": "Scientific",
    "Go": "Systems",
    "Groovy": "Enterprise",
    "HCL": "Infrastructure",
    "HTML/CSS": "Markup",
    "Java": "Enterprise",
    "JavaScript": "Web",
    "Julia": "Scientific",
    "Jupyter Notebook": "Data Science",
    "Kotlin": "Mobile",
    "Lua": "Scripting",
    "MATLAB": "Scientific",
    "Objective-C": "Mobile",
    "Perl": "Scripting",
    "PHP": "Web",
    "PL/SQL": "Database",
    "PowerShell": "Scripting",
    "Prolog": "Academic",
    "Python": "General Purpose",
    "R": "Data Science",
    "Ruby": "Web",
    "Rust": "Systems",
    "Scala": "Enterprise",
    "Scratch": "Educational",
    "Shell": "Scripting",
    "SQL": "Database",
    "Swift": "Mobile",
    "Transact-SQL": "Database",
    "TypeScript": "Web",
    "Visual Basic": "Legacy",
}

STACK_OVERFLOW_SVG_ID_LABELS = {
    "assembly": "Assembly Language",
    "bash-shell-power-shell": "Shell",
    "c": "C",
    "c-sharp": "C#",
    "c-plus-plus": "C++",
    "clojure": "Clojure",
    "cobol": "COBOL",
    "dart": "Dart",
    "delphi": "Delphi/Object Pascal",
    "elixir": "Elixir",
    "erlang": "Erlang",
    "f-sharp": "F#",
    "go": "Go",
    "groovy": "Groovy",
    "haskell": "Haskell",
    "html-css": "HTML/CSS",
    "java": "Java",
    "java-script": "JavaScript",
    "julia": "Julia",
    "kotlin": "Kotlin",
    "lisp": "Lisp",
    "lua": "Lua",
    "matlab": "MATLAB",
    "objective-c": "Objective-C",
    "perl": "Perl",
    "php": "PHP",
    "powershell": "PowerShell",
    "python": "Python",
    "r": "R",
    "ruby": "Ruby",
    "rust": "Rust",
    "scala": "Scala",
    "solidity": "Solidity",
    "sql": "SQL",
    "swift": "Swift",
    "type-script": "TypeScript",
    "visual-basic-net": "Visual Basic",
    "vba": "Visual Basic",
}

STACK_OVERFLOW_SVG_LABEL_ALIASES = {
    "Bash/Shell": "Shell",
    "JS": "JavaScript",
    "PY": "Python",
    "TS": "TypeScript",
}

SO_KEEP_LANGUAGES = {
    "Assembly Language",
    "C",
    "C#",
    "C++",
    "COBOL",
    "CSS",
    "Dart",
    "Delphi/Object Pascal",
    "F#",
    "Fortran",
    "Go",
    "Groovy",
    "Haskell",
    "HTML/CSS",
    "Java",
    "JavaScript",
    "Julia",
    "Kotlin",
    "Lua",
    "MATLAB",
    "Objective-C",
    "Perl",
    "PHP",
    "PowerShell",
    "Python",
    "R",
    "Ruby",
    "Rust",
    "Scala",
    "Shell",
    "SQL",
    "Swift",
    "TypeScript",
    "Visual Basic",
}

TECH_TITLE_RE = re.compile(
    r"\b("
    r"software|developer|engineer|programmer|devops|site reliability|sre|full[ -]?stack|"
    r"back[ -]?end|front[ -]?end|data scientist|machine learning|ml engineer|"
    r"platform engineer|cloud engineer|qa engineer|test automation|embedded|mobile developer|"
    r"application developer|systems engineer|security engineer"
    r")\b",
    re.IGNORECASE,
)

LANGUAGE_PATTERNS = {
    "Assembly Language": re.compile(r"\bassembly\b", re.IGNORECASE),
    "C": re.compile(r"(?<![a-z0-9+#])c(?![a-z0-9+#])", re.IGNORECASE),
    "C#": re.compile(r"\bc#\b|c sharp", re.IGNORECASE),
    "C++": re.compile(r"\bc\+\+\b|cpp\b", re.IGNORECASE),
    "COBOL": re.compile(r"\bcobol\b", re.IGNORECASE),
    "Dart": re.compile(r"\bdart\b", re.IGNORECASE),
    "Fortran": re.compile(r"\bfortran\b", re.IGNORECASE),
    "Go": re.compile(r"\bgo(lang)?\b", re.IGNORECASE),
    "Groovy": re.compile(r"\bgroovy\b", re.IGNORECASE),
    "HTML/CSS": re.compile(r"\bhtml\b|\bcss\b", re.IGNORECASE),
    "Java": re.compile(r"(?<!script )\bjava\b", re.IGNORECASE),
    "JavaScript": re.compile(r"\bjavascript\b|\bnode\.?js\b", re.IGNORECASE),
    "Julia": re.compile(r"\bjulia\b", re.IGNORECASE),
    "Kotlin": re.compile(r"\bkotlin\b", re.IGNORECASE),
    "Lua": re.compile(r"\blua\b", re.IGNORECASE),
    "MATLAB": re.compile(r"\bmatlab\b", re.IGNORECASE),
    "Objective-C": re.compile(r"\bobjective-?c\b", re.IGNORECASE),
    "Perl": re.compile(r"\bperl\b", re.IGNORECASE),
    "PHP": re.compile(r"\bphp\b", re.IGNORECASE),
    "PowerShell": re.compile(r"\bpowershell\b", re.IGNORECASE),
    "Python": re.compile(r"\bpython\b", re.IGNORECASE),
    "R": re.compile(r"(?<![a-z0-9])r(?![a-z0-9])|r language", re.IGNORECASE),
    "Ruby": re.compile(r"\bruby\b", re.IGNORECASE),
    "Rust": re.compile(r"\brust\b", re.IGNORECASE),
    "Scala": re.compile(r"\bscala\b", re.IGNORECASE),
    "Shell": re.compile(r"\bbash\b|\bshell\b|\bzsh\b", re.IGNORECASE),
    "SQL": re.compile(r"\bsql\b", re.IGNORECASE),
    "Swift": re.compile(r"\bswift\b", re.IGNORECASE),
    "TypeScript": re.compile(r"\btypescript\b", re.IGNORECASE),
    "Visual Basic": re.compile(r"\bvisual basic\b|\bvb\.?net\b|\bvba\b", re.IGNORECASE),
}


def ensure_dirs() -> None:
    RAW_DIR.mkdir(parents=True, exist_ok=True)
    DOCS_DIR.mkdir(parents=True, exist_ok=True)


def fetch_text(url: str, cache_path: Path | None = None) -> str:
    if cache_path and cache_path.exists():
        return cache_path.read_text(encoding="utf-8")

    request = Request(url, headers={"User-Agent": USER_AGENT})
    with urlopen(request) as response:
        text = response.read().decode("utf-8", errors="replace")

    if cache_path:
        cache_path.parent.mkdir(parents=True, exist_ok=True)
        cache_path.write_text(text, encoding="utf-8")
    return text


def open_text_stream(url: str):
    request = Request(url, headers={"User-Agent": USER_AGENT})
    response = urlopen(request)
    return io.TextIOWrapper(response, encoding="utf-8", errors="replace", newline="")


def normalize_language(name: str | None) -> str | None:
    if not name:
        return None
    cleaned = html.unescape(name).strip()
    cleaned = re.sub(r"\s+", " ", cleaned)
    key = cleaned.lower()
    return LANGUAGE_ALIASES.get(key, cleaned)


def language_category(name: str) -> str:
    return LANGUAGE_CATEGORIES.get(name, "General Purpose")


def canonical_so_rows(rows: Iterable[tuple[str, float]]) -> list[tuple[str, float]]:
    deduped: dict[str, float] = {}
    for raw_name, pct in rows:
        cleaned = html.unescape(raw_name).strip()
        if cleaned in {"HTML", "CSS"}:
            cleaned = "HTML/CSS"
        canonical = normalize_language(raw_name)
        if cleaned == "HTML/CSS":
            canonical = cleaned
        if canonical is None or canonical not in SO_KEEP_LANGUAGES:
            continue
        deduped[canonical] = max(pct, deduped.get(canonical, 0.0))
    return sorted(deduped.items(), key=lambda item: (-item[1], item[0]))


def first_index(haystack: str, needles: Iterable[str]) -> int:
    for needle in needles:
        position = haystack.find(needle)
        if position != -1:
            return position
    return -1


def parse_stackoverflow_svg(html_text: str) -> list[tuple[str, float]]:
    panel_start = first_index(
        html_text,
        [
            'id="most-popular-technologies-language"',
            'id="technology-programming-scripting-and-markup-languages-all-respondents"',
        ],
    )
    if panel_start == -1:
        raise ValueError("could not locate Stack Overflow language chart")
    panel_end = html_text.find("</svg>", panel_start)
    segment = html_text[panel_start:panel_end]

    pattern = re.compile(
        r'<g id="([^"]+)"><g role="listitem".*?<text aria-label="Response"[^>]*>(.*?)</text>'
        r'<text aria-label="Unit"[^>]*>([0-9]+(?:\.[0-9]+)?)%</text>',
        re.S,
    )
    rows: list[tuple[str, float]] = []
    for raw_id, raw_label, pct in pattern.findall(segment):
        label = html.unescape(re.sub(r"<!--.*?-->|<[^>]+>", "", raw_label, flags=re.S)).strip()
        label = STACK_OVERFLOW_SVG_LABEL_ALIASES.get(label, label)
        if not label:
            slug = re.sub(r"-[a-z0-9]{5,}$", "", raw_id)
            label = STACK_OVERFLOW_SVG_ID_LABELS.get(slug)
        if label:
            rows.append((label, float(pct)))
    return canonical_so_rows(rows)


def parse_stackoverflow_table(html_text: str) -> list[tuple[str, float]]:
    start = first_index(
        html_text,
        [
            'id="most-popular-technologies-language"',
            'id="technology-programming-scripting-and-markup-languages-all-respondents"',
        ],
    )
    if start == -1:
        raise ValueError("could not locate Stack Overflow language table")
    end = html_text.find("</table>", start)
    segment = html_text[start:end]
    pattern = re.compile(
        r'<td class="label[^"]*">\s*(.*?)\s*</td>\s*<td class="bar"[^>]*>.*?<span[^>]*>\s*([0-9]+(?:\.[0-9]+)?)%\s*</span>',
        re.S,
    )
    return canonical_so_rows((html.unescape(label).strip(), float(pct)) for label, pct in pattern.findall(segment))


def parse_stackoverflow_2018_2019(html_text: str) -> list[tuple[str, float]]:
    marker = "Programming, Scripting, and Markup Languages"
    start = html_text.find(marker)
    if start == -1:
        raise ValueError("could not locate Stack Overflow 2018/2019 section")
    segment = html_text[start:start + 40000]
    pattern = re.compile(
        r'<div class="bar-row">\s*<div class="bar-label">(.*?)</div>\s*'
        r'(?:<div class="bar-label"[^>]*>\s*([0-9]+(?:\.[0-9]+)?)%\s*</div>.*?<ul>|'
        r'<ul>.*?<span>\s*([0-9]+(?:\.[0-9]+)?)%\s*</span>)',
        re.S,
    )
    rows: list[tuple[str, float]] = []
    for label, div_pct, span_pct in pattern.findall(segment):
        pct = div_pct or span_pct
        rows.append((html.unescape(label).strip(), float(pct)))
    return canonical_so_rows(rows)


def parse_stackoverflow_legacy(html_text: str) -> list[tuple[str, float]]:
    match = re.search(
        r'<div class="bar-set[^"]*">.*?<div class="bar-label">J(?:ava|avascript)[^<]*</div>.*?</div>\s*</div>',
        html_text,
        re.S,
    )
    if not match:
        first_js = html_text.find('<div class="bar-label">JavaScript</div>')
        if first_js == -1:
            first_js = html_text.find('<div class="bar-label">Javascript</div>')
        if first_js == -1:
            raise ValueError("could not locate legacy Stack Overflow language bars")
        segment = html_text[first_js:first_js + 20000]
    else:
        segment = match.group(0)

    pattern = re.compile(
        r'<div class="bar-row">\s*<div class="bar-label">(.*?)</div>.*?<span>([0-9]+(?:\.[0-9]+)?)%</span>',
        re.S,
    )
    return canonical_so_rows((html.unescape(label).strip(), float(pct)) for label, pct in pattern.findall(segment))


def parse_stackoverflow(year: int) -> list[tuple[str, float]]:
    cache_path = RAW_DIR / "stack-overflow" / f"{year}.html"
    html_text = fetch_text(STACK_OVERFLOW_URLS[year], cache_path)
    if year == 2024:
        return parse_stackoverflow_svg(html_text)
    if year in {2020, 2021, 2022, 2023}:
        return parse_stackoverflow_table(html_text)
    if year in {2018, 2019}:
        return parse_stackoverflow_2018_2019(html_text)
    return parse_stackoverflow_legacy(html_text)


def ranks_from_percentages(rows: list[tuple[str, float]]) -> list[tuple[str, int, float]]:
    results: list[tuple[str, int, float]] = []
    previous_pct: float | None = None
    current_rank = 0
    for index, (language, pct) in enumerate(rows, start=1):
        if previous_pct is None or not math.isclose(previous_pct, pct, rel_tol=0, abs_tol=1e-9):
            current_rank = index
            previous_pct = pct
        results.append((language, current_rank, pct))
    return results


def parse_redmonk(year: int) -> list[tuple[str, int]]:
    cache_path = RAW_DIR / "redmonk" / f"{year}.html"
    html_text = fetch_text(REDMONK_URLS[year], cache_path)
    match = re.search(r"<p>1\s+.*?</p>", html_text, re.S)
    if not match:
        raise ValueError(f"could not locate RedMonk ranking block for {year}")
    block = match.group(0).replace("<br />", "\n").replace("<br/>", "\n").replace("<br>", "\n")
    text = re.sub(r"<[^>]+>", "", block)
    text = html.unescape(text)

    rows: list[tuple[str, int]] = []
    for line in text.splitlines():
        line = line.strip()
        if not line:
            continue
        matched = re.match(r"(\d+)\s+(.+)", line)
        if not matched:
            continue
        rank = int(matched.group(1))
        language = normalize_language(matched.group(2).strip())
        if language is None:
            continue
        rows.append((language, rank))
    return rows


def parse_path_commands(path: str) -> list[tuple[float, float]]:
    tokens = re.findall(r"[A-Za-z]|-?\d+(?:\.\d+)?", path)
    points: list[tuple[float, float]] = []
    index = 0
    current_x = 0.0
    current_y = 0.0
    command = None
    while index < len(tokens):
        token = tokens[index]
        if re.match(r"[A-Za-z]", token):
            command = token
            index += 1
            continue

        if command == "M":
            current_x = float(tokens[index])
            current_y = float(tokens[index + 1])
            points.append((current_x, current_y))
            index += 2
            command = "L"
            continue
        if command == "L":
            current_x = float(tokens[index])
            current_y = float(tokens[index + 1])
            points.append((current_x, current_y))
            index += 2
            continue
        if command == "l":
            current_x += float(tokens[index])
            current_y += float(tokens[index + 1])
            points.append((current_x, current_y))
            index += 2
            continue
        if command == "H":
            current_x = float(tokens[index])
            points.append((current_x, current_y))
            index += 1
            continue
        if command == "h":
            current_x += float(tokens[index])
            points.append((current_x, current_y))
            index += 1
            continue
        raise ValueError(f"unsupported SVG command {command!r}")
    return points


def y_at_x(points: list[tuple[float, float]], target_x: float) -> float | None:
    for first, second in zip(points, points[1:]):
        x1, y1 = first
        x2, y2 = second
        if min(x1, x2) - 1e-6 <= target_x <= max(x1, x2) + 1e-6:
            if math.isclose(x1, x2, abs_tol=1e-9):
                return y2
            ratio = (target_x - x1) / (x2 - x1)
            return y1 + ratio * (y2 - y1)
    if points and math.isclose(points[-1][0], target_x, abs_tol=1e-6):
        return points[-1][1]
    return None


def parse_github_octoverse_2019_svg() -> dict[int, list[tuple[str, int]]]:
    cache_path = RAW_DIR / "github" / "octoverse-2019.html"
    html_text = fetch_text(GITHUB_2019_OCTOVERSE_URL, cache_path)
    matches = re.findall(
        r'<g class="language" id="language--([^"]+)">.*?<path class="language-line" d="([^"]+)"',
        html_text,
        re.S,
    )
    target_years = {
        2015: 128.8,
        2016: 255.9,
        2017: 383.0,
        2018: 510.0,
        2019: 639.0,
    }
    y_positions_by_year: dict[int, list[tuple[str, float]]] = defaultdict(list)
    for raw_slug, path in matches:
        language = normalize_language(raw_slug.replace("_x23_", "#").replace("_x2B_", "+").replace("--", "-"))
        if language is None:
            continue
        language = language.replace("C++", "C++").replace("Objective-C", "Objective-C")
        if raw_slug == "c_x23_":
            language = "C#"
        elif raw_slug == "c_x2B__x2B_":
            language = "C++"
        elif raw_slug == "objective-c":
            language = "Objective-C"
        points = parse_path_commands(path)
        for year, target_x in target_years.items():
            y_value = y_at_x(points, target_x)
            if y_value is not None:
                y_positions_by_year[year].append((language, y_value))

    rankings: dict[int, list[tuple[str, int]]] = {}
    for year, rows in y_positions_by_year.items():
        ordered = sorted(rows, key=lambda item: (item[1], item[0]))
        rankings[year] = [(language, rank) for rank, (language, _) in enumerate(ordered, start=1)]
    return rankings


def parse_github_innovation_graph() -> dict[int, list[tuple[str, int]]]:
    totals: dict[int, dict[str, int]] = defaultdict(lambda: defaultdict(int))
    with open_text_stream(GITHUB_INNOVATION_GRAPH_URL) as stream:
        reader = csv.DictReader(stream)
        for row in reader:
            try:
                year = int(row["year"])
                quarter = int(row["quarter"])
                pushers = int(float(row["num_pushers"]))
            except (TypeError, ValueError):
                continue
            if year < 2020 or year > 2024 or quarter != 4:
                continue
            if row.get("language_type") != "programming":
                continue
            language = normalize_language(row.get("language"))
            if language is None:
                continue
            totals[year][language] += pushers

    rankings: dict[int, list[tuple[str, int]]] = {}
    for year, language_totals in totals.items():
        ordered = sorted(language_totals.items(), key=lambda item: (-item[1], item[0]))
        rankings[year] = [(language, rank) for rank, (language, _) in enumerate(ordered, start=1)]
    return rankings


def fetch_tiobe_series(language: str) -> list[tuple[dt.date, float]]:
    slug = TIOBE_PAGE_SLUGS[language]
    cache_path = RAW_DIR / "tiobe" / f"{slug}.html"
    html_text = fetch_text(f"https://www.tiobe.com/tiobe-index/{slug}/", cache_path)
    match = re.search(r"series:\s*\[\s*\{name\s*:\s*'[^']+',data\s*:\s*\[(.*?)\]\}\s*\]", html_text, re.S)
    if not match:
        raise ValueError(f"could not locate TIOBE series for {language}")
    series_text = match.group(1)
    rows: list[tuple[dt.date, float]] = []
    for year, month, day, value in re.findall(
        r"Date\.UTC\((\d+),\s*(\d+),\s*(\d+)\),\s*([0-9]+(?:\.[0-9]+)?)",
        series_text,
    ):
        rows.append((dt.date(int(year), int(month) + 1, max(1, int(day))), float(value)))
    return rows


def tiobe_popularity_rows() -> list[dict[str, object]]:
    rows: list[dict[str, object]] = []
    for language in sorted(TIOBE_PAGE_SLUGS):
        try:
            series = fetch_tiobe_series(language)
        except Exception as exc:  # pragma: no cover - network and source availability
            print(f"warning: skipping TIOBE series for {language}: {exc}", file=sys.stderr)
            continue

        yearly: dict[int, tuple[dt.date, float]] = {}
        for when, value in series:
            if 2015 <= when.year <= 2024:
                existing = yearly.get(when.year)
                if existing is None or when > existing[0]:
                    yearly[when.year] = (when, value)

        for year in sorted(yearly):
            rows.append(
                {
                    "language": language,
                    "year": year,
                    "source": "TIOBE",
                    "value": f"{yearly[year][1]:.2f}",
                }
            )
    return rows


def tiobe_ranking_rows() -> list[dict[str, object]]:
    rows: list[dict[str, object]] = []
    for year in range(2020, 2025):
        chosen_text = None
        for month_name in ("december", "january"):
            url = (
                "https://raw.githubusercontent.com/toUpperCase78/tiobe-index-ratings/master/"
                f"Year{year}/tiobe_index_{month_name}{year}.csv"
            )
            try:
                chosen_text = fetch_text(url)
                break
            except HTTPError:
                continue
        if chosen_text is None:
            continue
        reader = csv.DictReader(io.StringIO(chosen_text))
        rank_field = reader.fieldnames[1] if reader.fieldnames and len(reader.fieldnames) > 1 else None
        for row in reader:
            language = normalize_language(row.get("Programming Language"))
            if language is None or rank_field is None:
                continue
            rank_value = row.get(rank_field, "").strip()
            rating_value = row.get("Ratings(%)", "").strip()
            if not rank_value or not rating_value:
                continue
            try:
                rank = int(rank_value)
                rating = float(rating_value)
            except ValueError:
                continue
            rows.append(
                {
                    "language": language,
                    "year": year,
                    "source": "TIOBE",
                    "rank": rank,
                    "usage_percentage": f"{rating:.2f}",
                }
            )
    return rows


def yearly_millis_to_year(value: str) -> int | None:
    value = (value or "").strip()
    if not value:
        return None
    try:
        timestamp_ms = int(float(value))
    except ValueError:
        return None
    try:
        return dt.datetime.fromtimestamp(timestamp_ms / 1000, tz=dt.UTC).year
    except (OverflowError, OSError, ValueError):
        return None


def is_tech_posting(title: str, description: str) -> bool:
    combined = f"{title}\n{description}"
    return bool(TECH_TITLE_RE.search(combined))


def aggregate_job_postings() -> tuple[list[dict[str, object]], dict[int, int]]:
    class Aggregate:
        def __init__(self) -> None:
            self.count = 0
            self.min_total = 0.0
            self.min_count = 0
            self.max_total = 0.0
            self.max_count = 0

        def add(self, salary_min: float | None, salary_max: float | None) -> None:
            self.count += 1
            if salary_min is not None:
                self.min_total += salary_min
                self.min_count += 1
            if salary_max is not None:
                self.max_total += salary_max
                self.max_count += 1

        def avg_min(self) -> str:
            if self.min_count == 0:
                return ""
            return f"{self.min_total / self.min_count:.2f}"

        def avg_max(self) -> str:
            if self.max_count == 0:
                return ""
            return f"{self.max_total / self.max_count:.2f}"

    aggregates: dict[tuple[str, int, str], Aggregate] = {}
    posting_counts_by_year: dict[int, int] = defaultdict(int)

    with open_text_stream(JOB_POSTINGS_URL) as stream:
        reader = csv.DictReader(stream)
        for row in reader:
            title = (row.get("title") or "").strip()
            description = (row.get("description") or "").strip()
            skills = (row.get("skills_desc") or "").strip()
            if not title and not description:
                continue
            if not is_tech_posting(title, description):
                continue

            year = yearly_millis_to_year(row.get("listed_time") or "") or yearly_millis_to_year(row.get("original_listed_time") or "")
            if year is None or year < 2022 or year > 2024:
                continue

            text = "\n".join([title, description, skills])
            matched_languages = sorted(
                language for language, pattern in LANGUAGE_PATTERNS.items() if pattern.search(text)
            )
            if not matched_languages:
                continue

            posting_counts_by_year[year] += 1
            experience = (row.get("formatted_experience_level") or "").strip() or "Not Specified"

            currency = (row.get("currency") or "").strip().upper()
            min_salary = parse_float(row.get("min_salary"))
            max_salary = parse_float(row.get("max_salary"))
            normalized_salary = parse_float(row.get("normalized_salary"))
            if currency not in {"", "USD"}:
                min_salary = None
                max_salary = None
                normalized_salary = None
            if min_salary is None and normalized_salary is not None:
                min_salary = normalized_salary
            if max_salary is None and normalized_salary is not None:
                max_salary = normalized_salary

            for language in matched_languages:
                key = (language, year, experience)
                aggregates.setdefault(key, Aggregate()).add(min_salary, max_salary)

    rows: list[dict[str, object]] = []
    for (language, year, experience), aggregate in sorted(aggregates.items()):
        rows.append(
            {
                "language": language,
                "year": year,
                "source": "Job Postings",
                "region": "United States",
                "industry_sector": "Software & IT",
                "experience_level": experience,
                "job_postings": aggregate.count,
                "salary_min_usd": aggregate.avg_min(),
                "salary_max_usd": aggregate.avg_max(),
            }
        )
    return rows, dict(posting_counts_by_year)


def parse_float(value: str | None) -> float | None:
    if value is None:
        return None
    value = value.strip()
    if value == "":
        return None
    try:
        return float(value)
    except ValueError:
        return None


def write_csv(path: Path, fieldnames: list[str], rows: Iterable[dict[str, object]]) -> None:
    with path.open("w", encoding="utf-8", newline="") as handle:
        writer = csv.DictWriter(handle, fieldnames=fieldnames)
        writer.writeheader()
        for row in rows:
            writer.writerow(row)


def write_dataset_status(
    so_years: list[int],
    tiobe_years: list[int],
    tiobe_rank_years: list[int],
    github_years: list[int],
    redmonk_years: list[int],
    job_years: list[int],
    job_counts_by_year: dict[int, int],
) -> None:
    lines = [
        "# Dataset Status",
        "",
        "This project now uses real public-source data in place of the original development-only seed CSVs.",
        "",
        "## Selected Datasets",
        "",
        "### Stack Overflow Annual Developer Survey",
        "- Selected dataset: official Stack Overflow survey results pages for the `Programming, scripting, and markup languages` question.",
        "- Why this was selected: it is the closest official-public source to the thesis requirement and covers 2015-2024 without relying on fabricated values.",
        f"- Original source: Stack Overflow Developer Survey (`2015-2024`).",
        "- Download location: per-year public survey pages under `https://survey.stackoverflow.co/`.",
        f"- Years covered in import: {format_years(so_years)}.",
        "- Columns used: language label and published usage percentage for all respondents.",
        "- Cleaning performed: normalized naming (`Javascript` -> `JavaScript`, `Bash/Shell/PowerShell` -> `Shell`), filtered out non-language/framework entries, assigned yearly ranks from descending usage percentage.",
        "- Imported into: `developer_usage.csv` and `rankings.csv` with source `Stack Overflow`.",
        "- Limitations: old survey pages vary in HTML structure, so the extractor uses year-specific parsers. Results reflect published aggregates rather than respondent-level raw files.",
        "",
        "### TIOBE Index",
        "- Selected dataset: official TIOBE per-language history pages for yearly popularity values, supplemented by the public `toUpperCase78/tiobe-index-ratings` GitHub mirror for machine-readable 2020-2024 annual rank snapshots.",
        "- Why this was selected: official TIOBE pages expose real monthly historical ratings, while TIOBE does not publish a convenient historical bulk CSV for rank snapshots.",
        "- Original source: TIOBE Index.",
        "- Download locations:",
        "  - Official language history pages under `https://www.tiobe.com/tiobe-index/<language>/`.",
        "  - Public mirror for annual CSV snapshots: `https://github.com/toUpperCase78/tiobe-index-ratings`.",
        f"- Years covered in popularity import: {format_years(tiobe_years)}.",
        f"- Years covered in ranking import: {format_years(tiobe_rank_years)}.",
        "- Columns used: monthly rating history from official pages; rank and `Ratings(%)` from mirror CSV snapshots.",
        "- Cleaning performed: normalized language names, selected the latest available value in each year for popularity, and used December snapshots for rankings when available (falling back to January if needed).",
        "- Imported into: `popularity.csv` and `rankings.csv` with source `TIOBE`.",
        "- Limitations: machine-readable historical rank coverage is incomplete before 2020, so earlier TIOBE ranking rows are not bulk-imported even though popularity values are available from official per-language history pages.",
        "",
        "### GitHub Octoverse / GitHub Activity",
        "- Selected dataset: official GitHub Innovation Graph `languages.csv` for 2020-2024, plus the official 2019 Octoverse report SVG for the older `Top languages over time` rankings.",
        "- Why this was selected: Innovation Graph is the best official machine-readable GitHub language dataset now available; the 2019 Octoverse report still preserves earlier official ranking positions in its accessible SVG paths.",
        "- Original source: GitHub Octoverse and GitHub Innovation Graph.",
        "- Download locations:",
        "  - Innovation Graph CSV: `https://raw.githubusercontent.com/github/innovationgraph/main/data/languages.csv`.",
        "  - Octoverse report: `https://octoverse.github.com/2019/`.",
        f"- Years covered in import: {format_years(github_years)}.",
        "- Columns used: `num_pushers`, `language`, `language_type`, `year`, and `quarter` from Innovation Graph; top-language SVG line positions from the 2019 Octoverse report.",
        "- Cleaning performed: filtered Innovation Graph to `language_type=programming`, aggregated global Q4 pushers by language, normalized names, and reconstructed 2015-2019 rank order from official SVG line geometry.",
        "- Imported into: `rankings.csv` with source `GitHub`.",
        "- Limitations: GitHub methodology changes between Octoverse report eras and Innovation Graph, so rankings are comparable at a high level but not perfectly identical across the full decade.",
        "",
        "### RedMonk Programming Language Rankings",
        "- Selected dataset: official RedMonk January ranking posts for each year 2015-2024.",
        "- Why this was selected: it matches the thesis source directly and provides a stable annual snapshot without relying on copies.",
        "- Original source: RedMonk Programming Language Rankings.",
        "- Download location: official posts on `https://redmonk.com/sogrady/`.",
        f"- Years covered in import: {format_years(redmonk_years)}.",
        "- Columns used: published rank list from each January post.",
        "- Cleaning performed: extracted the ranking block, normalized naming, preserved ties where RedMonk published them.",
        "- Imported into: `rankings.csv` with source `RedMonk`.",
        "- Limitations: RedMonk reflects a composite of GitHub and Stack Overflow discussion/activity rather than direct usage or demand.",
        "",
        "### Technology Job Postings",
        "- Selected dataset: public raw GitHub mirror of the Kaggle `arshkon/linkedin-job-postings` dataset (`LinkedIn Job Postings (2023-2024)`).",
        "- Why this was selected: among the publicly reachable options reviewed, it best matches the thesis scope by covering real LinkedIn postings across 2023-2024 while preserving salary, experience, and posting-text fields needed for language-demand extraction.",
        "- Original source: Kaggle `arshkon/linkedin-job-postings` (`LinkedIn Job Postings (2023-2024)`).",
        "- Download location: `https://media.githubusercontent.com/media/Ryungje/DATA607/refs/heads/main/Project%203/LinkedIn%20Job%20Postings/postings.csv`.",
        f"- Years covered in import: {format_years(job_years)}.",
        "- Columns used: `title`, `description`, `skills_desc`, `formatted_experience_level`, `listed_time`, `original_listed_time`, `min_salary`, `max_salary`, `normalized_salary`, and `currency`.",
        "- Cleaning performed: filtered to tech-role postings by title/description keywords, matched programming languages from posting text, normalized annual salary fields to USD where available, and aggregated counts by language/year/experience level.",
        f"- Approximate posting counts retained after filtering by year: {format_job_counts(job_counts_by_year)}.",
        "- Imported into: `job_demand.csv` with source `Job Postings`.",
        "- Limitations: this source is LinkedIn-centric rather than a blended LinkedIn/Indeed export, the mirrored file is a public redistribution rather than the original Kaggle download endpoint, the dataset is US-heavy, and language demand is inferred from posting text rather than an explicit normalized skills table. Although the upstream dataset is described as `2023-2024`, the retained rows for this project's tech-language aggregation fell in 2024.",
        "",
        "## Supportive Thesis Sources Not Imported",
        "- JetBrains Developer Ecosystem reports and other narrative industry reports are cited by the thesis, but they are not imported because the current project schema is built around yearly popularity/ranking/usage/job-demand records rather than narrative or survey commentary.",
        "",
        "## Development-Only Data Policy",
        "- No sample, mock, or fabricated rows are used in the generated CSVs produced by `scripts/prepare_real_datasets.py`.",
    ]
    DATASET_STATUS_PATH.write_text("\n".join(lines) + "\n", encoding="utf-8")


def format_years(years: list[int]) -> str:
    if not years:
        return "none"
    if years == list(range(min(years), max(years) + 1)):
        return f"{years[0]}-{years[-1]}"
    return ", ".join(str(year) for year in years)


def format_job_counts(job_counts_by_year: dict[int, int]) -> str:
    if not job_counts_by_year:
        return "none"
    return ", ".join(f"{year}: {count}" for year, count in sorted(job_counts_by_year.items()))


def main() -> int:
    ensure_dirs()

    stackoverflow_usage_rows: list[dict[str, object]] = []
    stackoverflow_ranking_rows: list[dict[str, object]] = []
    stackoverflow_years: list[int] = []
    for year in range(2015, 2025):
        rows = parse_stackoverflow(year)
        if not rows:
            continue
        stackoverflow_years.append(year)
        for language, pct in rows:
            stackoverflow_usage_rows.append(
                {
                    "language": language,
                    "year": year,
                    "source": "Stack Overflow",
                    "region": "Global",
                    "usage_percentage": f"{pct:.2f}",
                }
            )
        for language, rank, pct in ranks_from_percentages(rows):
            stackoverflow_ranking_rows.append(
                {
                    "language": language,
                    "year": year,
                    "source": "Stack Overflow",
                    "rank": rank,
                    "usage_percentage": f"{pct:.2f}",
                }
            )

    redmonk_rows: list[dict[str, object]] = []
    redmonk_years: list[int] = []
    for year in range(2015, 2025):
        rows = parse_redmonk(year)
        if not rows:
            continue
        redmonk_years.append(year)
        for language, rank in rows:
            redmonk_rows.append(
                {
                    "language": language,
                    "year": year,
                    "source": "RedMonk",
                    "rank": rank,
                    "usage_percentage": "",
                }
            )

    github_rows: list[dict[str, object]] = []
    github_years: set[int] = set()
    for year, rows in parse_github_octoverse_2019_svg().items():
        github_years.add(year)
        for language, rank in rows:
            github_rows.append(
                {
                    "language": language,
                    "year": year,
                    "source": "GitHub",
                    "rank": rank,
                    "usage_percentage": "",
                }
            )
    for year, rows in parse_github_innovation_graph().items():
        github_years.add(year)
        for language, rank in rows:
            github_rows.append(
                {
                    "language": language,
                    "year": year,
                    "source": "GitHub",
                    "rank": rank,
                    "usage_percentage": "",
                }
            )

    tiobe_popularity = tiobe_popularity_rows()
    tiobe_rankings = tiobe_ranking_rows()

    job_rows, job_counts_by_year = aggregate_job_postings()

    rankings_rows = stackoverflow_ranking_rows + redmonk_rows + github_rows + tiobe_rankings
    developer_usage_rows = stackoverflow_usage_rows
    popularity_rows = tiobe_popularity

    language_names = sorted(
        {
            row["language"]
            for row in popularity_rows
        }
        | {row["language"] for row in rankings_rows}
        | {row["language"] for row in developer_usage_rows}
        | {row["language"] for row in job_rows}
    )
    languages_rows = [{"name": name, "category": language_category(str(name))} for name in language_names]

    write_csv(DATA_DIR / "languages.csv", ["name", "category"], languages_rows)
    write_csv(DATA_DIR / "popularity.csv", ["language", "year", "source", "value"], popularity_rows)
    write_csv(
        DATA_DIR / "rankings.csv",
        ["language", "year", "source", "rank", "usage_percentage"],
        rankings_rows,
    )
    write_csv(
        DATA_DIR / "developer_usage.csv",
        ["language", "year", "source", "region", "usage_percentage"],
        developer_usage_rows,
    )
    write_csv(
        DATA_DIR / "job_demand.csv",
        [
            "language",
            "year",
            "source",
            "region",
            "industry_sector",
            "experience_level",
            "job_postings",
            "salary_min_usd",
            "salary_max_usd",
        ],
        job_rows,
    )

    write_dataset_status(
        so_years=stackoverflow_years,
        tiobe_years=sorted({int(row["year"]) for row in tiobe_popularity}),
        tiobe_rank_years=sorted({int(row["year"]) for row in tiobe_rankings}),
        github_years=sorted(github_years),
        redmonk_years=redmonk_years,
        job_years=sorted(job_counts_by_year),
        job_counts_by_year=job_counts_by_year,
    )

    print(f"Wrote {DATA_DIR / 'languages.csv'}")
    print(f"Wrote {DATA_DIR / 'popularity.csv'}")
    print(f"Wrote {DATA_DIR / 'rankings.csv'}")
    print(f"Wrote {DATA_DIR / 'developer_usage.csv'}")
    print(f"Wrote {DATA_DIR / 'job_demand.csv'}")
    print(f"Wrote {DATASET_STATUS_PATH}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
