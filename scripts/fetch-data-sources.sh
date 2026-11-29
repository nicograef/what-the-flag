#!/usr/bin/env bash
# fetch-data-sources.sh – vendor the pinned country sources into data/sources/
#
# Usage:
#   scripts/fetch-data-sources.sh [mledoze] [cldr] [wikidata] [wikimedia] [wiktionary] [wikipedia] [flag-icons]
#   MLEDOZE_REV=<commit> CLDR_TAG=<tag> FLAG_ICONS_TAG=<tag> PAGEVIEWS_END=<YYYY-MM> scripts/fetch-data-sources.sh
#
# What it does:
#   1. Fetches each named source, or every source when none is named, into a temporary directory:
#      mledoze/countries at MLEDOZE_REV, cldr-json at CLDR_TAG (sparse: the de territory names,
#      the de and en language names, the language aliases, the territory languages, the likely subtags,
#      the script metadata), flag-icons at
#      FLAG_ICONS_TAG, and the Wikidata capitals.csv and geography.csv by POSTing
#      data/sources/wikidata/capitals.rq and geography.rq to the SPARQL endpoint, and heritage.csv and
#      sitelinks.csv from heritage.rq and sitelinks.rq. The wikimedia
#      source POSTs data/sources/wikidata/articles.rq for each country's German Wikipedia article,
#      then sums each article's monthly user pageviews over the 12 full months ending at
#      PAGEVIEWS_END, one request at a time as the API's access policy asks. The wiktionary source
#      takes each WIKTIONARY_ENTRIES page's current revision and renders the Translations section under
#      its English part of speech at that revision. The wikipedia source reads heritage.csv and
#      sitelinks.csv, staged or vendored, and takes the plain-text de and en lead of each country's
#      article and of its three heritage sites with the most sitelinks (ties by the lower Q number),
#      each with its current revision id from one TextExtracts request per batch of 20 titles
#   2. Only after every download succeeded, replaces each named data/sources/<source>/ with the
#      files the importer reads plus the source's LICENSE, writes capitals.csv and geography.csv
#      as served (CRLF), and writes wikidata/heritage.csv, sitelinks.csv, articles.csv and
#      wikimedia/pageviews.csv, the wiktionary source's <entry>.html files, manifest.csv and the
#      CC BY-SA 4.0 LICENSE, and the wikipedia source's <lang>/<Qid>.txt leads, manifest.csv and LICENSE
#
# It writes nothing outside DATA_DIR/sources and nothing of an unnamed source.
# A pin change also updates data/SOURCES.md by hand.
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

MLEDOZE_REV="${MLEDOZE_REV:-fa4f62182d19ff4f8b325cde6387c9cd9d80955a}"
CLDR_TAG="${CLDR_TAG:-49.0.0}"
FLAG_ICONS_TAG="${FLAG_ICONS_TAG:-v7.6.0}"
PAGEVIEWS_END="${PAGEVIEWS_END:-2026-10}"
DATA_DIR="${DATA_DIR:-$PROJECT_ROOT/data}"

SOURCES_DIR="$DATA_DIR/sources"
QUERY_FILE="$SOURCES_DIR/wikidata/capitals.rq"
ARTICLES_QUERY="$SOURCES_DIR/wikidata/articles.rq"
GEOGRAPHY_QUERY="$SOURCES_DIR/wikidata/geography.rq"
HERITAGE_QUERY="$SOURCES_DIR/wikidata/heritage.rq"
SITELINKS_QUERY="$SOURCES_DIR/wikidata/sitelinks.rq"
CLDR_NAMES="cldr-json/cldr-localenames-full"
CLDR_CORE="cldr-json/cldr-core"
CLDR_LOCALES=(de en)
ALL_SOURCES=(mledoze cldr wikidata wikimedia wiktionary wikipedia flag-icons)
SPARQL_ENDPOINT="https://query.wikidata.org/sparql"
PAGEVIEWS_API="https://wikimedia.org/api/rest_v1/metrics/pageviews/per-article/de.wikipedia.org/all-access/user"
WIKTIONARY_API="https://en.wiktionary.org/w/api.php"
WIKIPEDIA_LANGS=(de en)
ENTITY_PREFIX="http://www.wikidata.org/entity/"
# entry|page title|English part of speech whose Translations section the entry vendors.
# The "no" entry moved its translations to a subpage.
WIKTIONARY_ENTRIES=(
  "hello|hello|Interjection"
  "thank-you|thank you|Interjection"
  "goodbye|goodbye|Interjection"
  "yes|yes|Particle"
  "no|no/translations|Particle"
)
CC_BY_SA_LEGALCODE="https://creativecommons.org/licenses/by-sa/4.0/legalcode.txt"
USER_AGENT="what-the-flag-data-fetch/1.0 (https://what-the-flag.de)"

info()  { printf '[INFO]  %s\n' "$1"; }
fatal() { printf '[ERROR] %s\n' "$1" >&2; exit 1; }

# ── Pre-flight ──

for cmd in git curl jq; do
  command -v "$cmd" >/dev/null 2>&1 || fatal "Missing required command '$cmd'."
done
# The query file marks DATA_DIR as the data directory before any directory under it is replaced.
[[ -f "$QUERY_FILE" ]] || fatal "No $QUERY_FILE; DATA_DIR must point at the repository's data/."

if (($# == 0)); then
  set -- "${ALL_SOURCES[@]}"
fi
for source in "$@"; do
  [[ " ${ALL_SOURCES[*]} " == *" $source "* ]] \
    || fatal "Unknown source '$source'; expected any of: ${ALL_SOURCES[*]}."
done
SELECTED=" $* "
selected() { [[ "$SELECTED" == *" $1 "* ]]; }

WORK_DIR="$(mktemp -d)"
trap 'rm -rf "$WORK_DIR"' EXIT
STAGE="$WORK_DIR/stage"
mkdir -p "$STAGE"

# ── Download and stage ──

if selected mledoze; then
  info "mledoze/countries at $MLEDOZE_REV"
  git init -q "$WORK_DIR/mledoze"
  git -C "$WORK_DIR/mledoze" remote add origin https://github.com/mledoze/countries.git
  git -C "$WORK_DIR/mledoze" fetch -q --depth 1 origin "$MLEDOZE_REV"
  git -C "$WORK_DIR/mledoze" -c advice.detachedHead=false checkout -q FETCH_HEAD
  mkdir -p "$STAGE/mledoze-countries"
  cp "$WORK_DIR/mledoze/dist/countries.json" "$WORK_DIR/mledoze/LICENSE" "$STAGE/mledoze-countries/"
fi

if selected cldr; then
  info "cldr-json at $CLDR_TAG"
  git -c advice.detachedHead=false clone -q --depth 1 --branch "$CLDR_TAG" \
    --filter=blob:none --sparse https://github.com/unicode-org/cldr-json.git "$WORK_DIR/cldr"
  sparse_paths=("$CLDR_CORE/supplemental")
  for locale in "${CLDR_LOCALES[@]}"; do
    sparse_paths+=("$CLDR_NAMES/main/$locale")
  done
  git -C "$WORK_DIR/cldr" sparse-checkout set "${sparse_paths[@]}"
  for locale in "${CLDR_LOCALES[@]}"; do
    mkdir -p "$STAGE/cldr/$locale"
    cp "$WORK_DIR/cldr/$CLDR_NAMES/main/$locale/languages.json" "$STAGE/cldr/$locale/"
  done
  cp "$WORK_DIR/cldr/$CLDR_NAMES/main/de/territories.json" "$STAGE/cldr/de/"
  mkdir -p "$STAGE/cldr/supplemental"
  cp "$WORK_DIR/cldr/$CLDR_CORE/supplemental/aliases.json" "$WORK_DIR/cldr/$CLDR_CORE/supplemental/territoryInfo.json" \
    "$WORK_DIR/cldr/$CLDR_CORE/supplemental/likelySubtags.json" "$STAGE/cldr/supplemental/"
  # Cone mode checks out the files beside a sparse directory, so the package root's scriptMetadata.json is there.
  cp "$WORK_DIR/cldr/$CLDR_CORE/scriptMetadata.json" "$STAGE/cldr/"
  # The packages share one LICENSE, which governs their data files; the repository root's covers the scripts.
  cp "$WORK_DIR/cldr/$CLDR_NAMES/LICENSE" "$STAGE/cldr/"
fi

if selected flag-icons; then
  info "flag-icons at $FLAG_ICONS_TAG"
  git -c advice.detachedHead=false clone -q --depth 1 --branch "$FLAG_ICONS_TAG" \
    https://github.com/lipis/flag-icons.git "$WORK_DIR/flag-icons"
  mkdir -p "$STAGE/flag-icons/4x3"
  cp "$WORK_DIR/flag-icons/flags/4x3/"*.svg "$STAGE/flag-icons/4x3/"
  cp "$WORK_DIR/flag-icons/LICENSE" "$STAGE/flag-icons/"
fi

if selected wikidata; then
  # Wikidata rate-limits to 1 request per minute during outages, hence the 65-second retry delay.
  info "Wikidata capitals, geography, heritage sites and sitelinks"
  mkdir -p "$STAGE/wikidata"
  for query in "$QUERY_FILE" "$GEOGRAPHY_QUERY"; do
    curl --silent --show-error --fail --retry 3 --retry-delay 65 \
      --header 'Accept: text/csv' --user-agent "$USER_AGENT" \
      --data-urlencode "query@$query" --output "$STAGE/wikidata/$(basename "$query" .rq).csv" \
      "$SPARQL_ENDPOINT"
  done
  # Every field is quoted, so the wikipedia source reads these CSVs with one jq pattern.
  for query in "$HERITAGE_QUERY" "$SITELINKS_QUERY"; do
    name="$(basename "$query" .rq)"
    curl --silent --show-error --fail --retry 3 --retry-delay 65 \
      --header 'Accept: application/sparql-results+json' --user-agent "$USER_AGENT" \
      --data-urlencode "query@$query" --output "$WORK_DIR/$name.json" "$SPARQL_ENDPOINT"
    jq -r '.head.vars as $vars | ($vars | join(",")),
      (.results.bindings[] as $row | [$vars[] | $row[.].value // ""] | @csv)' \
      "$WORK_DIR/$name.json" > "$STAGE/wikidata/$name.csv"
  done
fi

if selected wikimedia; then
  start="$(date -d "$PAGEVIEWS_END-01 -11 months" +%Y%m%d)00"
  end="$(date -d "$PAGEVIEWS_END-01 +1 month -1 day" +%Y%m%d)00"
  info "Wikidata dewiki articles and their pageviews from $start to $end"
  mkdir -p "$STAGE/wikimedia"
  curl --silent --show-error --fail --retry 3 --retry-delay 65 \
    --header 'Accept: application/sparql-results+json' --user-agent "$USER_AGENT" \
    --data-urlencode "query@$ARTICLES_QUERY" --output "$WORK_DIR/articles.json" \
    "$SPARQL_ENDPOINT"
  jq -r '"iso2,article", (.results.bindings[] | [.iso2.value, .article.value] | @csv)' \
    "$WORK_DIR/articles.json" > "$STAGE/wikimedia/articles.csv"
  echo "article,views" > "$STAGE/wikimedia/pageviews.csv"
  jq -r '.results.bindings[].article.value' "$WORK_DIR/articles.json" | LC_ALL=C sort -u | while IFS= read -r article; do
    path="$(jq -rn --arg t "$article" '$t | gsub(" "; "_") | @uri')"
    views="$(curl --silent --show-error --fail --retry 3 --user-agent "$USER_AGENT" \
      "$PAGEVIEWS_API/$path/monthly/$start/$end" | jq -e '[.items[].views] | add')" \
      || fatal "No pageviews for $article"
    jq -rn --arg a "$article" --argjson v "$views" '[$a, $v] | @csv' >> "$STAGE/wikimedia/pageviews.csv"
  done
fi

if selected wiktionary; then
  info "Wiktionary translation sections at each entry's current revision"
  mkdir -p "$STAGE/wiktionary"
  echo "entry,title,revision,url" > "$STAGE/wiktionary/manifest.csv"
  for spec in "${WIKTIONARY_ENTRIES[@]}"; do
    IFS='|' read -r entry title pos <<< "$spec"
    curl --silent --show-error --fail --retry 3 --user-agent "$USER_AGENT" --get \
      --data-urlencode "page=$title" --data 'action=parse&prop=sections|revid&format=json&formatversion=2' \
      --output "$WORK_DIR/sections.json" "$WIKTIONARY_API"
    revision="$(jq -e '.parse.revid' "$WORK_DIR/sections.json")" || fatal "No revision of Wiktionary $title"
    # Section numbers nest: English is n, its part of speech n.m, that part's Translations n.m.k.
    index="$(jq -er --arg pos "$pos" '.parse.sections as $s
      | ($s | map(select(.level == "2" and .line == "English"))[0].number) as $en
      | ($s | map(select(.line == $pos and (.number | startswith($en + "."))))[0].number) as $p
      | $s | map(select(.line == "Translations" and (.number | startswith($p + "."))))[0].index' \
      "$WORK_DIR/sections.json")" || fatal "No English $pos Translations section in Wiktionary $title"
    curl --silent --show-error --fail --retry 3 --user-agent "$USER_AGENT" --get \
      --data "action=parse&oldid=$revision&section=$index&prop=text&disableeditsection=1&disablelimitreport=1&format=json&formatversion=2" \
      --output "$WORK_DIR/section.json" "$WIKTIONARY_API"
    jq -er '.parse.text' "$WORK_DIR/section.json" > "$STAGE/wiktionary/$entry.html" \
      || fatal "No rendered section $index of Wiktionary $title at $revision"
    jq -rn --arg e "$entry" --arg t "$title" --arg r "$revision" \
      '[$e, $t, $r, "https://en.wiktionary.org/wiki/" + ($t | gsub(" "; "_"))] | @csv' >> "$STAGE/wiktionary/manifest.csv"
  done
  curl --silent --show-error --fail --retry 3 --user-agent "$USER_AGENT" \
    --output "$STAGE/wiktionary/LICENSE" "$CC_BY_SA_LEGALCODE"
fi

if selected wikipedia; then
  info "Wikipedia leads at each article's current revision"
  # csv_rows parses a CSV whose every field is quoted into one JSON array per row, the header dropped.
  csv_rows='split("\n")[1:][] | select(. != "") | [scan("\"((?:[^\"]|\"\")*)\"") | .[0] | gsub("\"\""; "\"")]'
  wikidata_csv() { if [[ -f "$STAGE/wikidata/$1" ]]; then echo "$STAGE/wikidata/$1"; else echo "$SOURCES_DIR/wikidata/$1"; fi; }
  # One line per lead: lang, Qid, article title.
  {
    jq -rRs --arg p "$ENTITY_PREFIX" "$csv_rows"' | (.[1] | ltrimstr($p)) as $q
      | (["de", $q, .[2]], ["en", $q, .[3]]) | select(.[2] != "") | @tsv' "$(wikidata_csv sitelinks.csv)"
    jq -rRs --arg p "$ENTITY_PREFIX" "[$csv_rows]"' | group_by(.[0])[]
      | map({q: (.[1] | ltrimstr($p)), de: .[4], en: .[5], links: (.[6] | tonumber)})
      | sort_by(-.links, (.q | ltrimstr("Q") | tonumber))[:3][]
      | (["de", .q, .de], ["en", .q, .en]) | select(.[2] != "") | @tsv' "$(wikidata_csv heritage.csv)"
  } | LC_ALL=C sort -u > "$WORK_DIR/leads.tsv"
  for lang in "${WIKIPEDIA_LANGS[@]}"; do
    mkdir -p "$STAGE/wikipedia/$lang"
    awk -F '\t' -v l="$lang" '$1 == l' "$WORK_DIR/leads.tsv" | split -l 20 - "$WORK_DIR/batch-$lang-"
  done
  : > "$WORK_DIR/manifest.body"
  for batch in "$WORK_DIR"/batch-*; do
    lang="$(cut -f1 "$batch" | head -n1)"
    titles="$(cut -f3 "$batch" | paste -sd '|')"
    curl --silent --show-error --fail --retry 3 --user-agent "$USER_AGENT" --get \
      --data-urlencode "titles=$titles" \
      --data 'action=query&prop=extracts|revisions&exintro=1&explaintext=1&exlimit=20&rvprop=ids&redirects=1&format=json&formatversion=2' \
      --output "$WORK_DIR/extracts.json" "https://$lang.wikipedia.org/w/api.php"
    jq -e 'has("continue") | not' "$WORK_DIR/extracts.json" >/dev/null \
      || fatal "TextExtracts split the $lang batch $(basename "$batch"); its leads came from more than one request"
    while IFS=$'\t' read -r _ qid title; do
      lead="$(jq -ce --arg t "$title" '.query as $r
        | ([$r.normalized[]? | select(.from == $t) | .to][0] // $t) as $n
        | ([$r.redirects[]? | select(.from == $n) | .to][0] // $n) as $page
        | $r.pages[] | select(.title == $page and (.missing | not))
        | {title, revision: .revisions[0].revid, extract}' "$WORK_DIR/extracts.json")" \
        || fatal "No $lang Wikipedia page $title for $qid"
      jq -er '.extract | select(test("\\S"))' <<< "$lead" > "$STAGE/wikipedia/$lang/$qid.txt" \
        || fatal "An empty lead in $lang Wikipedia $title for $qid"
      jq -r --arg l "$lang" --arg q "$qid" \
        '[$l + ":" + $q, $l, .title, (.revision | tostring), "https://" + $l + ".wikipedia.org/wiki/" + (.title | gsub(" "; "_"))] | @csv' \
        <<< "$lead" >> "$WORK_DIR/manifest.body"
    done < "$batch"
  done
  { echo "id,lang,title,revision,url"; LC_ALL=C sort "$WORK_DIR/manifest.body"; } > "$STAGE/wikipedia/manifest.csv"
  curl --silent --show-error --fail --retry 3 --user-agent "$USER_AGENT" \
    --output "$STAGE/wikipedia/LICENSE" "$CC_BY_SA_LEGALCODE"
fi

# ── Replace ──

for source in mledoze-countries cldr wiktionary wikipedia flag-icons; do
  [[ -d "$STAGE/$source" ]] || continue
  rm -rf "${SOURCES_DIR:?}/$source"
  cp -R "$STAGE/$source" "$SOURCES_DIR/$source"
done
if [[ -d "$STAGE/wikidata" ]]; then
  cp "$STAGE/wikidata/capitals.csv" "$STAGE/wikidata/geography.csv" "$STAGE/wikidata/heritage.csv" \
    "$STAGE/wikidata/sitelinks.csv" "$SOURCES_DIR/wikidata/"
fi
if [[ -d "$STAGE/wikimedia" ]]; then
  cp "$STAGE/wikimedia/articles.csv" "$SOURCES_DIR/wikidata/articles.csv"
  mkdir -p "$SOURCES_DIR/wikimedia"
  cp "$STAGE/wikimedia/pageviews.csv" "$SOURCES_DIR/wikimedia/pageviews.csv"
fi

info "Vendored into $SOURCES_DIR; review with: git diff --stat -- data/sources"
