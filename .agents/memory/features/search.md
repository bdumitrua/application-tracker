# Search (SRCH)
Full-text `q` on the applications board/table and on the Companies tab, from
an SQLite FTS5 index next to the data.

## Criteria
SRCH-1 `q` matches every word (AND); the last word also as a prefix from one letter: «Янд» finds «Яндекс»
SRCH-2 Russian and English word forms match: «собеседования» finds «собеседование»; ё = е; case ignored
SRCH-3 only the signed-in user's records are found
SRCH-4 highlights only fields with a match, wrapped in `\u0001`…`\u0002`; short fields whole, long ones up to 2 fragments of ~160 chars
SRCH-5 syntax characters and operators in `q` are plain text; `q` without letters or digits finds nothing
SRCH-7 the index changes in the same transaction as the record: a saved record is found at once, a deleted one never; renaming a company, source, resume, field or option updates the applications that show it
SRCH-9 letters sent as a letter and a mark (й, ё from a Mac) are the same letters: in the search, in highlights and in unique names; links stay as written
SRCH-8 `tracker reindex` rebuilds the index from the records; twice gives the same result

## Why
2026-12-23 SQLite FTS5 instead of a search server: nothing extra to install. It has no Russian stemming, so words are stemmed in Go (SRCH-2).
