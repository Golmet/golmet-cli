// Descoberta e shape do PACOTE DE LOCALE em um diretório (fonte do
// `golmet i18n lint/status/diff/scaffold`). Dois formatos convivem no MESMO
// diretório — a compatibilidade com o formato publicado HOJE é
// inegociável:
//
//   - legacy-flat (formato atual do pack): um `<locale>.yaml` flat
//     dot-notation, SEM manifest — o que o loader de locales extras aceita
//     via GOLMET_EXTRA_LOCALES_DIR. Cobertura computa pela comparação de
//     key sets; staleness é UNKNOWN (sem source_hash).
//
//   - rich (produto do `golmet i18n scaffold`):
//
//     <locale>.yaml            — TODAS as keys do catálogo EN (seed = texto EN)
//     <locale>.manifest.json   — source_hash, core_version, coverage, reviewed,
//     key_hashes (hash POR KEY do valor EN na hora do
//     scaffold — detecta staleness por key)
//     <locale>.glossary.yaml   — termo → tradução fixa (opcional)
//     overrides.yaml           — terminologia da org, compartilhado do diretório
//     (opcional; escrito vazio pelo scaffold, só se ausente)
//
// Hashes canônicos: CanonicalCatalogHash = SHA-256 da serialização
// determinística do catálogo (keys ordenadas, `key\x1fvalue\n`); ValueHash =
// SHA-256 do valor. O manifest grava o hash do catálogo EN na hora do
// scaffold; o lint recomputa contra o EN atual — divergiu = locale stale.
package i18n

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Formatos de pacote de locale (reportados pelo status/lint).
const (
	FormatEmbedded = "embedded"    // dentro do binário (en, pt-BR)
	FormatLegacy   = "legacy-flat" // <locale>.yaml sem manifest (formato publicado hoje)
	FormatRich     = "rich"        // <locale>.yaml + manifest (+ glossário/overrides)
	manifestSuffix = ".manifest.json"
	glossarySuffix = ".glossary.yaml"
	overridesFile  = "overrides.yaml"
	manifestFormat = "rich"
)

// Manifest do pacote rich (JSON, UTF-8 sem BOM, LF). Campos extras em
// manifests escritos à mão são ignorados (decode tolerante); a AUSÊNCIA de
// source_hash degrada a staleness para unknown (aviso no lint).
type Manifest struct {
	Locale       string            `json:"locale"`
	Format       string            `json:"format"`
	SourceHash   string            `json:"source_hash,omitempty"`
	CoreVersion  string            `json:"core_version,omitempty"`
	Coverage     float64           `json:"coverage,omitempty"`
	Reviewed     bool              `json:"reviewed"`
	ScaffoldedAt string            `json:"scaffolded_at,omitempty"`
	KeyHashes    map[string]string `json:"key_hashes,omitempty"`
}

// LocalePack — um locale descoberto num diretório (+ seus arquivos satélite
// parseados). ParseErr/ManifestErr guardam falhas de leitura/parse PARA
// REPORTAR (o lint aponta; o loader de runtime skipa — papéis diferentes).
type LocalePack struct {
	Locale  string
	Format  string // FormatLegacy | FormatRich
	Dir     string
	Catalog map[string]string
	// caminhos (vazios = não existem)
	CatalogPath   string
	ManifestPath  string
	GlossaryPath  string
	OverridesPath string
	// conteúdo dos satélites (nil = ausente)
	Manifest  *Manifest
	Glossary  map[string]string
	Overrides map[string]string
	// erros de leitura/parse — reportados como findings, nunca panica
	ParseErr     error
	ManifestErr  error
	GlossaryErr  error
	OverridesErr error
}

// DiscoverLocales varre dir (não-recursivo, só *.yaml — mesmo contrato do
// loader de locales extras) e devolve os pacotes ordenados por locale.
// Regras de nome: base do arquivo = locale (externalLocaleName); os
// satélites (<locale>.glossary.yaml, overrides.yaml) NÃO viram catálogos.
// Um <locale>.manifest.json ao lado promove o pacote a rich.
func DiscoverLocales(dir string) ([]LocalePack, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	overridesPath := ""
	byLocale := map[string]*LocalePack{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.EqualFold(filepath.Ext(name), ".yaml") {
			continue // .yml e outros: ignorados (mesmo contrato do loader)
		}
		base := name[:len(name)-len(filepath.Ext(name))]
		if strings.EqualFold(base, "overrides") {
			overridesPath = filepath.Join(dir, name)
			continue
		}
		if loc := strings.TrimSuffix(base, glossarySuffixKey(base)); loc != base {
			// <locale>.glossary.yaml — satélite, processado depois do catálogo
			if lp := ensurePack(byLocale, loc, dir); lp != nil {
				lp.GlossaryPath = filepath.Join(dir, name)
			}
			continue
		}
		loc, lerr := ExternalLocaleName(base)
		if lerr != nil {
			continue // nome fora do contrato (§ choke point) — não é catálogo
		}
		lp := ensurePack(byLocale, loc, dir)
		lp.CatalogPath = filepath.Join(dir, name)
		lp.Catalog, lp.ParseErr = readCatalogFile(lp.CatalogPath)
		// manifest ao lado → rich
		mp := filepath.Join(dir, base+manifestSuffix)
		if fi, serr := os.Stat(mp); serr == nil && !fi.IsDir() {
			lp.ManifestPath = mp
			lp.Manifest, lp.ManifestErr = readManifestFile(mp)
		}
		if lp.Manifest != nil {
			lp.Format = FormatRich
		}
	}
	// glossário descoberto antes do catálogo (ordem do ReadDir) já tem pack;
	// glossário sem catálogo = pacote só de glossário (reporta como legacy vazio)
	overrides := map[string]string{}
	var overridesErr error
	if overridesPath != "" {
		overrides, overridesErr = readCatalogFile(overridesPath)
	}
	out := make([]LocalePack, 0, len(byLocale))
	for _, lp := range byLocale {
		// glossário (satélite por locale) — parse quando o arquivo existe
		if lp.GlossaryPath != "" {
			lp.Glossary, lp.GlossaryErr = readCatalogFile(lp.GlossaryPath)
		}
		if overridesPath != "" {
			lp.OverridesPath = overridesPath
			lp.Overrides = overrides
			lp.OverridesErr = overridesErr
		}
		out = append(out, *lp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Locale < out[j].Locale })
	return out, nil
}

// ensurePack cria/recupera o pack do locale e fixa o formato default
// (legacy até um manifest promover a rich). Nome inválido → nil (o caller
// skipa — choke point do nome).
func ensurePack(byLocale map[string]*LocalePack, locale, dir string) *LocalePack {
	loc, err := ExternalLocaleName(locale)
	if err != nil {
		return nil
	}
	if lp, ok := byLocale[loc]; ok {
		return lp
	}
	lp := &LocalePack{Locale: loc, Format: FormatLegacy, Dir: dir}
	byLocale[loc] = lp
	return lp
}

// glossarySuffixKey devolve o sufixo ".glossary" (case-insensitive) quando o
// base o carrega; "" caso contrário.
func glossarySuffixKey(base string) string {
	if len(base) > len(".glossary") && strings.EqualFold(base[len(base)-len(".glossary"):], ".glossary") {
		return base[len(base)-len(".glossary"):]
	}
	return ""
}

// readCatalogFile lê e parseia um YAML flat key → valor.
func readCatalogFile(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var m map[string]string
	if uerr := yaml.Unmarshal(data, &m); uerr != nil {
		return nil, uerr
	}
	if m == nil {
		m = map[string]string{}
	}
	return m, nil
}

// readManifestFile lê e parseia o manifest JSON.
func readManifestFile(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var mf Manifest
	if jerr := json.Unmarshal(data, &mf); jerr != nil {
		return nil, jerr
	}
	return &mf, nil
}

// ---- hashes canônicos ----

// CanonicalCatalogHash — SHA-256 da serialização determinística do
// catálogo: keys ordenadas, cada linha `key\x1fvalue\n`. É o source_hash
// gravado pelo scaffold e recomputado pelo lint contra o EN atual.
func CanonicalCatalogHash(cat map[string]string) string {
	keys := make([]string, 0, len(cat))
	for k := range cat {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	h := sha256.New()
	for _, k := range keys {
		h.Write([]byte(k))
		h.Write([]byte{0x1f})
		h.Write([]byte(cat[k]))
		h.Write([]byte{'\n'})
	}
	return hex.EncodeToString(h.Sum(nil))
}

// ValueHash — SHA-256 do valor de UMA key (o key_hashes do manifest).
func ValueHash(v string) string {
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}

// embeddedCatalog devolve uma CÓPIA do catálogo EFETIVO de um locale
// (embed + override externo via env — o que o runtime serve) para os
// checks de leitura. Resolução por NOME CANÔNICO (sem fallback para en —
// unknown é "não existe", não "vira en"). ok=false = locale inexistente.
func embeddedCatalog(locale string) (map[string]string, bool) {
	load()
	cat, ok := catalogs[localeKey(locale)]
	if !ok {
		return nil, false
	}
	out := make(map[string]string, len(cat))
	for k, v := range cat {
		out[k] = v
	}
	return out, true
}

// enCatalog — o catálogo EN CANÔNICO: o embedado PURO, SEM o override
// externo via env (freeze da referência). Um en.yaml hostil de pack pode
// mudar o RENDER (runtime, por design do loader) mas NUNCA a referência:
// cobertura/paridade/staleness dos checks, orphans de override e o seed
// do scaffold computam sempre contra o EN embedado completo.
// Fonte de todos os checks de paridade.
func enCatalog() map[string]string {
	load()
	cat, ok := reference[BaseLocale]
	if !ok {
		cat = map[string]string{}
	}
	out := make(map[string]string, len(cat))
	for k, v := range cat {
		out[k] = v
	}
	return out
}

// isEmbeddedLocale — o locale vive no binário (sem dir)? Resolução por
// nome canônico (fr NÃO é embarcado só porque unknown cairia em en).
func isEmbeddedLocale(locale string) bool {
	l := localeKey(locale)
	return l == BaseLocale || l == "pt-BR"
}

// hashEqual — comparação de hash em TEMPO CONSTANTE (o source_hash vem de
// arquivo do pack, superfície hostile-adjacent): length guard antes do
// compare, sem early-exit por conteúdo.
func hashEqual(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// statForLocale computa o LocaleStat de um pacote descoberto (lint/status).
// A paridade é sempre contra o EN efetivo.
func statForLocale(lp *LocalePack, en map[string]string) LocaleStat {
	st := LocaleStat{
		Locale: lp.Locale,
		Format: lp.Format,
		Keys:   len(lp.Catalog),
	}
	// cobertura: key sets vs EN
	for k := range en {
		if _, ok := lp.Catalog[k]; !ok {
			st.Missing = append(st.Missing, k)
		}
	}
	for k := range lp.Catalog {
		if _, ok := en[k]; !ok {
			st.Extra = append(st.Extra, k)
		}
	}
	sort.Strings(st.Missing)
	sort.Strings(st.Extra)
	st.Covered = len(en) - len(st.Missing)
	if len(en) > 0 {
		st.Coverage = float64(st.Covered) / float64(len(en))
	}
	if lp.ParseErr != nil {
		st.ParseErr = lp.ParseErr.Error()
		return st // sem catálogo parseável, os demais checks não rodam
	}
	// placeholders e ICU por key
	for k, v := range lp.Catalog {
		if enV, ok := en[k]; ok && !verbsMatch(enV, v) {
			st.Placeholder = append(st.Placeholder, k)
		}
		if err := ValidateICU(v); err != nil {
			st.ICU = append(st.ICU, fmt.Sprintf("%s (%v)", k, err))
		}
	}
	sort.Strings(st.Placeholder)
	sort.Strings(st.ICU)
	// staleness
	switch {
	case lp.Manifest == nil:
		st.Staleness = "unknown" // legacy: sem source_hash, sem julgamento
	case lp.ManifestErr != nil:
		st.Staleness = "unknown"
	case lp.Manifest.SourceHash == "":
		st.Staleness = "unknown"
	default:
		st.SourceHash = lp.Manifest.SourceHash
		st.CoreVersion = lp.Manifest.CoreVersion
		rv := lp.Manifest.Reviewed
		st.Reviewed = &rv
		if hashEqual(lp.Manifest.SourceHash, CanonicalCatalogHash(en)) {
			st.Staleness = "ok"
		} else {
			st.Staleness = "stale"
			st.Stale = staleKeys(lp.Manifest, en)
		}
	}
	return st
}

// staleKeys — keys cujo valor EN mudou desde o scaffold (key_hashes por
// key; manifests sem key_hashes = coarse: só o aviso de source_hash).
func staleKeys(mf *Manifest, en map[string]string) []string {
	if len(mf.KeyHashes) == 0 {
		return nil
	}
	var out []string
	for k, hash := range mf.KeyHashes {
		if cur, ok := en[k]; ok && ValueHash(cur) != hash {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}
