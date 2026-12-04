/*
Copyright 2018-2026 Ruohang Feng <rh@vonng.com>
*/
package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// dictionary is the bilingual UI vocabulary shared with the browser modules.
// web/js/dict.js is its single source: an ES module whose default export is a
// strict JSON object, so both runtimes read the same strings.
type dictionary struct {
	Groups []dimGroup                      `json:"dimGroups"`
	Values map[string]map[string][2]string `json:"dimValues"`
	Cats   map[string][2]string            `json:"cats"`
	UI     map[string][2]string            `json:"ui"`
	Dims   []dimDef                        `json:"dims"`
}

type dimGroup struct {
	Title string
	Dims  []string
}

// The shared dictionary represents groups as [title, [dimension names]].
func (g *dimGroup) UnmarshalJSON(data []byte) error {
	var pair []json.RawMessage
	if err := json.Unmarshal(data, &pair); err != nil {
		return err
	}
	if len(pair) != 2 {
		return fmt.Errorf("invalid dimension group %s", data)
	}
	if err := json.Unmarshal(pair[0], &g.Title); err != nil {
		return err
	}
	return json.Unmarshal(pair[1], &g.Dims)
}

// dimDef describes one catalog dimension of the /list index.
type dimDef struct {
	Name  string `json:"name"`
	Key   string `json:"key"`
	Label string `json:"label"`
	Desc  string `json:"d"`
	Field string `json:"field"`
}

var dict = mustLoadDictionary()

func mustLoadDictionary() *dictionary {
	raw, err := webFS.ReadFile("web/js/dict.js")
	if err != nil {
		panic(fmt.Sprintf("read embedded dictionary: %v", err))
	}
	d, err := parseDictionary(raw)
	if err != nil {
		panic(err)
	}
	return d
}

// parseDictionary extracts the JSON object between the first '{' and the last
// '}' of the module source and decodes it.
func parseDictionary(raw []byte) (*dictionary, error) {
	start, end := bytes.IndexByte(raw, '{'), bytes.LastIndexByte(raw, '}')
	if start < 0 || end <= start {
		return nil, fmt.Errorf("web/js/dict.js holds no JSON object")
	}
	var d dictionary
	if err := json.Unmarshal(raw[start:end+1], &d); err != nil {
		return nil, fmt.Errorf("decode web/js/dict.js (the export must stay strict JSON): %w", err)
	}
	if len(d.UI) == 0 || len(d.Dims) == 0 {
		return nil, fmt.Errorf("web/js/dict.js is missing its ui or dims tables")
	}
	return &d, nil
}

// pick returns the English or Chinese half of a bilingual pair.
func pick(lang string, pair [2]string) string {
	if lang == "zh" {
		return pair[1]
	}
	return pair[0]
}

// bi chooses between inline English and Chinese strings.
func bi(lang, en, zh string) string {
	if lang == "zh" {
		return zh
	}
	return en
}

// uiText mirrors t() in web/js/i18n.js: a dictionary lookup with {name}
// placeholders. Values are trusted HTML; unknown keys echo the key.
func uiText(lang, key string, vars ...string) string {
	pair, ok := dict.UI[key]
	if !ok {
		return key
	}
	s := pick(lang, pair)
	for i := 0; i+1 < len(vars); i += 2 {
		s = strings.ReplaceAll(s, "{"+vars[i]+"}", vars[i+1])
	}
	return s
}

// catName mirrors catName() in web/js/i18n.js.
func catName(lang, code string) string {
	if pair, ok := dict.Cats[code]; ok {
		return pick(lang, pair)
	}
	return code
}

// dimByName returns the definition of one /list/{dim} dimension.
func dimByName(name string) (dimDef, bool) {
	for _, d := range dict.Dims {
		if d.Name == name {
			return d, true
		}
	}
	return dimDef{}, false
}
