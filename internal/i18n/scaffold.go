// `golmet i18n scaffold` — escreve o PACOTE RICH de um locale novo
// (ARCHITECTURE-I18N §9, linha scaffold): todas as keys do catálogo EN
// efetivo com o PRÓPRIO TEXTO EN como seed de tradução, manifest com
// source_hash da hora do scaffold (+ key_hashes por key para o staleness
// fino), glossário vazio e overrides vazio.
//
// Refusa sobrescrever um locale existente sem o confirm explícito
// (--force-confirm). Recusa também os locales EMBARCADOS: `en` É a fonte
// canônica (scaffold de en = no-op semântico) e pt-BR não mora em pack
// (invariante §6 — o secundário embarcado é o port da org).
//
// Compatibilidade inegociável: o scaffold é ADITIVO — o formato legacy-flat
// existente segue carregando; o loader não lê manifest/glossário (campos
// ignorados por ele) e o scaffold nunca reescreve catálogo de outro locale.
// UTF-8 sem BOM, LF.
package i18n

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// ErrLocaleExists — o locale já existe no dir e o confirm não veio (o CLI
// mapeia para exit 2 com a mensagem).
var ErrLocaleExists = errors.New("locale exists")

// ScaffoldOptions — dir resolved pelo CLI; CoreVersion vem do binário
// (cli.Version via ldflags; "dev" no build local).
type ScaffoldOptions struct {
	Dir         string
	Locale      string
	Force       bool // --force-confirm: sobrescreve catálogo+manifest
	CoreVersion string
}

// ScaffoldReport — o que foi escrito/preservado (JSON + base do human).
type ScaffoldReport struct {
	Locale  string   `json:"locale"`
	Dir     string   `json:"dir"`
	Format  string   `json:"format"`
	Written []string `json:"written"`
	Skipped []string `json:"skipped,omitempty"` // glossário/overrides existentes preservados
	Keys    int      `json:"keys"`              // keys semeadas (todas as do EN efetivo)
}

// Scaffold executa o pacote rich. Locale passa pelo choke point do engine
// (ExternalLocaleName: normaliza E valida — `../evil`, `a/b`, `..`,
// `pt-BR!` são recusados com erro ANTES de virarem caminho/cabeçalho).
// En/pt-BR → erro (embarcados).
func Scaffold(opts ScaffoldOptions) (*ScaffoldReport, error) {
	if strings.TrimSpace(opts.Dir) == "" {
		return nil, fmt.Errorf("%s", T("i18n.err.no_locales_dir"))
	}
	loc, lerr := ExternalLocaleName(opts.Locale)
	if lerr != nil {
		return nil, lerr
	}
	if isEmbeddedLocale(loc) {
		return nil, fmt.Errorf("%s", T("i18n.err.embedded_refused", loc))
	}
	en := enCatalog()
	if len(en) == 0 {
		return nil, fmt.Errorf("%s", T("i18n.err.empty_base"))
	}
	catPath := filepath.Join(opts.Dir, loc+".yaml")
	manPath := filepath.Join(opts.Dir, loc+manifestSuffix)
	if !opts.Force {
		for _, p := range []string{catPath, manPath} {
			if _, err := os.Stat(p); err == nil {
				return nil, fmt.Errorf("%w: %s", ErrLocaleExists, T("i18n.err.exists_confirm", loc))
			}
		}
	}
	if err := os.MkdirAll(opts.Dir, 0o755); err != nil {
		return nil, err
	}
	rep := &ScaffoldReport{Locale: loc, Dir: opts.Dir, Format: FormatRich, Keys: len(en)}

	// catálogo: seed = texto EN (a tradução acontece key a key depois).
	// Emissão por yaml.Node com estilo DOUBLE-QUOTED para TODO valor: o
	// emitter do yaml.v3 perde \n LEADING em estilo bloco (verificado) —
	// aspas duplas garantem round-trip exato dos seeds (valores com \n
	// inicial e blocos ICU).
	cat := make(map[string]string, len(en))
	for k, v := range en {
		cat[k] = v
	}
	body, err := marshalCatalogYAML(cat)
	if err != nil {
		return nil, err
	}
	header := "# Locale " + loc + " — scaffolded from the canonical EN catalog (seed = EN source text).\n" +
		"# Translate key a key; placeholders (fmt verbs), flags/IDs and ICU plural blocks are invariants.\n" +
		"# Source hash at scaffold time lives in " + loc + manifestSuffix + ".\n"
	if err := os.WriteFile(catPath, []byte(header+"\n"+string(body)), 0o644); err != nil {
		return nil, err
	}
	rep.Written = append(rep.Written, catPath)

	// manifest: source_hash do catálogo EN AGORA + hash por key (staleness fino)
	mf := Manifest{
		Locale:       loc,
		Format:       manifestFormat,
		SourceHash:   CanonicalCatalogHash(en),
		CoreVersion:  opts.CoreVersion,
		Coverage:     1.0, // semeadura completa
		Reviewed:     false,
		ScaffoldedAt: time.Now().UTC().Format(time.RFC3339),
		KeyHashes:    make(map[string]string, len(en)),
	}
	for k, v := range en {
		mf.KeyHashes[k] = ValueHash(v)
	}
	data, err := json.MarshalIndent(mf, "", "  ")
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(manPath, append(data, '\n'), 0o644); err != nil {
		return nil, err
	}
	rep.Written = append(rep.Written, manPath)

	// glossário: esqueleto vazio (cria; NUNCA sobrescreve conteúdo humano)
	glPath := filepath.Join(opts.Dir, loc+glossarySuffix)
	if _, err := os.Stat(glPath); os.IsNotExist(err) {
		gl := fmt.Sprintf("# Glossary %s — term -> fixed translation (frozen terms; e.g. DAG: DAG).\n# One pair per line; empty translations fail the lint.\n{}\n", loc)
		if err := os.WriteFile(glPath, []byte(gl), 0o644); err != nil {
			return nil, err
		}
		rep.Written = append(rep.Written, glPath)
	} else {
		rep.Skipped = append(rep.Skipped, glPath)
	}

	// overrides: compartilhado do diretório — só nasce se ausente
	ovPath := filepath.Join(opts.Dir, overridesFile)
	if _, err := os.Stat(ovPath); os.IsNotExist(err) {
		ov := "# Organization overrides — key -> value on top of the locale catalog.\n# Every key must exist in the EN catalog (orphans fail the lint).\n{}\n"
		if err := os.WriteFile(ovPath, []byte(ov), 0o644); err != nil {
			return nil, err
		}
		rep.Written = append(rep.Written, ovPath)
	} else {
		rep.Skipped = append(rep.Skipped, ovPath)
	}
	return rep, nil
}

// marshalCatalogYAML serializa o catálogo (keys ordenadas) com valores em
// estilo double-quoted — round-trip exato (o emitter bloco do yaml.v3
// perde \n inicial; verificado no experimento do F3-1).
func marshalCatalogYAML(cat map[string]string) ([]byte, error) {
	keys := make([]string, 0, len(cat))
	for k := range cat {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	root := &yaml.Node{Kind: yaml.MappingNode}
	for _, k := range keys {
		root.Content = append(root.Content,
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: k},
			&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: cat[k], Style: yaml.DoubleQuotedStyle},
		)
	}
	return yaml.Marshal(root)
}

// Human — render textual do scaffold.
func (r *ScaffoldReport) Human() string {
	var b strings.Builder
	b.WriteString(T("i18n.scaffold.done", r.Locale, r.Keys))
	for _, p := range r.Written {
		b.WriteString(T("i18n.scaffold.file", p))
	}
	for _, p := range r.Skipped {
		b.WriteString(T("i18n.scaffold.skipped", p))
	}
	return b.String()
}
