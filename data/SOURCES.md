# Data sources

Each source sits unchanged under `sources/`, and its `LICENSE` governs its files.
`scripts/fetch-data-sources.sh` refreshes them from the pins below; a pin change updates this table by hand.

| Source | URL | Commit or tag | Files | Licence | Fetched |
| --- | --- | --- | --- | --- | --- |
| mledoze/countries | <https://github.com/mledoze/countries> | `fa4f62182d19ff4f8b325cde6387c9cd9d80955a` | `sources/mledoze-countries/countries.json` (upstream `dist/countries.json`; the importer reads `idd` for calling codes, `cca3` and `borders` for land neighbours, and `area` and `landlocked` for derived facts among its fields), `LICENSE` | ODbL-1.0 | 2026-11-26 |
| Unicode CLDR | <https://github.com/unicode-org/cldr-json> | `49.0.0` | `sources/cldr/de/territories.json`, `sources/cldr/{de,en}/languages.json` (upstream `cldr-json/cldr-localenames-full/main/<lang>/`), `sources/cldr/supplemental/{aliases,territoryInfo,likelySubtags}.json` (upstream `cldr-json/cldr-core/supplemental/`; likely subtags give a phrase set's script), `sources/cldr/scriptMetadata.json` (upstream `cldr-json/cldr-core/`; script metadata gives its `dir`), the packages' shared `LICENSE` | Unicode-3.0 | 2026-11-29 |
| Wikidata | <https://query.wikidata.org/sparql> | none; the queries `sources/wikidata/capitals.rq`, `articles.rq`, `geography.rq`, `heritage.rq` and `sitelinks.rq` | `sources/wikidata/capitals.csv`, CRLF as served; `sources/wikidata/articles.csv`, each country's German Wikipedia article; `sources/wikidata/geography.csv`, CRLF as served, each country's highest and lowest points with their elevations and its driving side for derived facts; `sources/wikidata/heritage.csv`, each country's items with a World Heritage Site designation, their de and en articles and sitelink counts; `sources/wikidata/sitelinks.csv`, each country's item and its de and en articles; the last two for drafted facts | CC0-1.0 | capitals 2026-11-26, articles 2026-11-28, geography 2026-11-28, heritage and sitelinks 2026-11-29 |
| Wikimedia pageviews | <https://wikimedia.org/api/rest_v1/metrics/pageviews/> | `PAGEVIEWS_END` `2026-10`: monthly `agent=user` views of each article in `articles.csv`, 2025-11 to 2026-10 | `sources/wikimedia/pageviews.csv`, the 12-month sum per article | CC0-1.0 | 2026-11-28 |
| Wiktionary | <https://en.wiktionary.org> | the revision per entry in `sources/wiktionary/manifest.csv` | `sources/wiktionary/<entry>.html`, the rendered Translations section of hello, thank you, goodbye, yes and no/translations, for derived phrase sets; `manifest.csv` (`entry,title,revision,url`); `LICENSE` | CC BY-SA 4.0 | 2026-11-29 |
| Wikipedia | <https://de.wikipedia.org>, <https://en.wikipedia.org> | the revision per lead in `sources/wikipedia/manifest.csv` | `sources/wikipedia/<lang>/<Qid>.txt`, the plain-text lead of each country's de and en article and of its three heritage sites with the most sitelinks, which the draft tool reads and the catalogue never holds; `manifest.csv` (`id,lang,title,revision,url`); `LICENSE` | CC BY-SA 4.0 | 2026-11-29 |
| lipis/flag-icons | <https://github.com/lipis/flag-icons> | `v7.6.0` | `sources/flag-icons/4x3/*.svg` (271 files, upstream `flags/4x3/`), `LICENSE` | MIT | 2026-11-26 |

The project curates the files below without an upstream source; NOTICE puts them under ODbL-1.0 with the dataset.

| File | Holds |
| --- | --- |
| `overrides.json` | Corrections to the sources, language families, blocked languages, the `callingCodes` section, which excludes a country from calling-code questions and names the codes it uses, the `borders` section, which removes mledoze errors and blocks borders a player could argue, and the `officialUseOnly` section, which marks a country whose listed languages are only in official use, each with its reason |
| `currency-units.json` | Each pool currency's unit name without the country, in German and English, and its currency family |
| `phrase-sets.json` | Judgements of the generated phrase sets by id and hash, written phrase sets with their https `source`, and `wiktionaryCodes`, which maps a catalogue language code to the code and optional script Wiktionary lists it under where they differ |
| `facts.json` | Judgements of the generated facts by id and hash, each accepting, editing or rejecting one, and written facts with their https `source` |
| `regional-languages.json` | Regional, minority, creole and indigenous languages, each with `spokenIn`, the pool countries where it is established and not official, `blockedIn`, those with a diaspora or a small community, and its https `source` |

`make data` writes the derived facts and phrase sets to `generated/`, which NOTICE also puts under ODbL-1.0; the importer owns that folder.
The draft tool writes drafted facts and its calls to `drafted/`, which NOTICE also puts under ODbL-1.0.

German country and capital names follow the Auswärtiges Amt [Länderverzeichnis für den amtlichen Gebrauch](https://www.auswaertiges-amt.de/resource/blob/215256/1be251028e07b08a89e6b65aba71f271/laenderverzeichnis-data.pdf) (Stand 28.07.2026), a reference that is not vendored.
Where it uses another name word than CLDR or Wikidata, a `countryNames` or `capitalLabels` override applies it and cites it; its designators and inverted forms, such as "Republik Korea", never replace a common name.
A `nameExceptions` entry keeps the source form where the AA form is unfamiliar to German players, such as Nauru for Naoero.
