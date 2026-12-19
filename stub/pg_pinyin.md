## Usage

Sources:

- [v0.0.11](https://github.com/aiyou178/pg_pinyin/releases/tag/v0.0.11)
- [readme.md](https://github.com/aiyou178/pg_pinyin/blob/v0.0.11/readme.md)
- [pg_pinyin--0.0.10--0.0.11.sql](https://github.com/aiyou178/pg_pinyin/blob/v0.0.11/pg_pinyin--0.0.10--0.0.11.sql)
- [sql/data/NOTICE.md](https://github.com/aiyou178/pg_pinyin/blob/v0.0.11/sql/data/NOTICE.md)

- [Upstream source](https://github.com/aiyou178/pg_pinyin/releases/tag/v0.0.9)
- [Upstream source](https://github.com/aiyou178/pg_pinyin/blob/v0.0.9/readme.md)
- [Upstream source](https://github.com/aiyou178/pg_pinyin/blob/v0.0.9/pg_pinyin--0.0.8--0.0.9.sql)

- [pg_pinyin v0.0.8 README](https://github.com/aiyou178/pg_pinyin/blob/v0.0.8/readme.md)
- [pg_pinyin v0.0.8 control file](https://github.com/aiyou178/pg_pinyin/blob/v0.0.8/pg_pinyin.control)
- [0.0.7 to 0.0.8 upgrade SQL](https://github.com/aiyou178/pg_pinyin/blob/v0.0.8/pg_pinyin--0.0.7--0.0.8.sql)
- [0.0.8 parallel read-only regression](https://github.com/aiyou178/pg_pinyin/blob/v0.0.8/test/pgtap/04_parallel_read_only.sql)
- [0.0.8 implementation](https://github.com/aiyou178/pg_pinyin/blob/v0.0.8/src/lib.rs)

pg_pinyin romanizes Chinese text and exposes tokenizer and query helpers for search applications. Use pg_pinyin to create stable Pinyin search keys, tokenize Han text, or expand Pinyin input into a pg_search regular-expression query.

0.0.11 supports PostgreSQL 15–19. Install the library for the matching server major before applying the packaged SQL update.

### Create the Extension

    CREATE EXTENSION pg_pinyin;

The extension is relocatable and does not require shared_preload_libraries or a server restart.

### Romanize Text

Romanize character by character or use word-aware segmentation:

    SELECT pinyin_char_romanize('重庆');
    SELECT pinyin_word_romanize('重庆火锅');
    SELECT pinyin_word_romanize('重庆火锅', '_custom');

The optional suffix selects custom dictionary tables; it is not an output separator. For example, _custom selects pinyin.pinyin_mapping_custom and pinyin.pinyin_words_custom, whose entries override the built-in dictionaries. Word mode uses dictionary segmentation to resolve contextual pronunciations. Clear the suffix cache after modifying these tables using public.pinyin_clear_suffix_cache('_custom').

### Use pg_search Tokenizer Input

Word romanization also accepts a pg_search tokenizer result when that extension is available:

    SELECT pinyin_word_romanize(
      description::pdb.icu::text[]
    )
    FROM documents;

The overload returns romanized text; it does not expose a row-per-token API. Use the plain-text overload when pg_search tokenization is not required.

### Build a pg_search Query

When pg_search was installed before pg_pinyin, pg_pinyin provides a typed overload that returns pdb.query:

    SELECT *
    FROM documents
    WHERE id @@@ pinyin_regex_phrase(
      'chong qing',
      slope => 1,
      max_expansions => 64,
      generated_pinyin => true
    );

If pg_search is absent, the same entry point is installed as an error-reporting stub rather than silently returning a different type. Install dependencies in the intended order and test the function signature after upgrades.

### Object Index

- pinyin_char_romanize(text [, suffix]) returns character-based Pinyin text.
- pinyin_word_romanize(text [, suffix]) returns dictionary-segmented Pinyin text.
- pinyin_word_romanize(tokenizer_input [, suffix]) accepts a pg_search tokenizer result.
- pinyin_regex_phrase(text, slope, max_expansions, generated_pinyin) constructs a pg_search Pinyin phrase query when that integration is available.
- pinyin_regex_phrase_patterns is an internal pattern-building helper; prefer the public query function.

### Operational Notes

The extension ships generated character and word dictionaries in its pinyin schema. Treat those tables as extension-managed data rather than application tables. Romanization is normalization, not translation, and ambiguous or domain-specific readings may require application-side review.

### 0.0.9 query modes and batch input

Version 0.0.9 used pgrx 0.20.0 and introduced the query modes and batch interfaces below. PostgreSQL 19 was a release candidate at the time.

Explicit apostrophes preserve syllable boundaries such as xi'an. pinyin_regex_phrase_mode adds opt-in full, initials, autocomplete and auto modes; pinyin_phrase provides exact native term/phrase queries for plain syllable fields. Use a mode matching the field encoding and user intent. pg_search remains optional and its native phrase APIs must be available for that integration.

pinyin_word_romanize_batch(text[]) accepts independent plain-text documents with NULL and optional suffix handling. Use the documented COPY staging/batch workflow for imports. Embedded Rust pattern parsers are immutable and parallel safe without runtime SPI; this does not imply every dictionary-dependent romanization function has the same contract. Existing defaults remain available; malformed explicit-mode input raises errors rather than searching a silently truncated prefix.

### 0.0.10 Parsing and Compatibility

Version 0.0.10 adds PostgreSQL 19 GA support. Its minimum server minors are 15.20, 16.16, 17.12, 18.7 and 19.0; source builds use pgrx 0.20.1. The core extension does not require pg_search; the release's pg_search integration was validated separately on PostgreSQL 18 with pg_search 0.27.0.

Longest-first parsing can now backtrack when a complete sequence exists: tuikuanguize resolves to tui kuan gui ze. Explicit spaces, apostrophes and tone boundaries still constrain parsing. Dictionary lookup caches now respect snapshot and command state, savepoint rollback, dictionary refresh and suffix-table changes. Tokenizer cast caching respects role and privilege changes, including casts returning SQL NULL.

### Embedded dictionary in 0.0.11

Install the matching package, reconnect and run `ALTER EXTENSION pg_pinyin UPDATE TO '0.0.11'`. The upgrade preserves existing function OIDs, generated columns and custom dictionary rows. When the tables match the bundled dictionary, lookups can use an embedded read-only copy. Check `pinyin_dictionary_status()` before changing any entries. The package includes the dictionary attribution and licenses.
