-- The rowid is the id of the record. Only the index is kept, not the texts: they are read from the records.
-- "words" holds the words as they are written, for the prefix of the last one; "stems" their word forms.

-- +goose Up
CREATE VIRTUAL TABLE application_search USING fts5 (
    words, stems, content = '', contentless_delete = 1, tokenize = "unicode61 remove_diacritics 0"
);
CREATE VIRTUAL TABLE company_search USING fts5 (
    words, stems, content = '', contentless_delete = 1, tokenize = "unicode61 remove_diacritics 0"
);
