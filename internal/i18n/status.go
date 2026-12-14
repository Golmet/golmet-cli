// `golmet i18n status` e `golmet i18n diff` — leituras derivadas do estado
// real dos pacotes (ARCHITECTURE-I18N §9): cobertura, keys em fallback
// (missing → servidas pelo fallback EN), staleness e delta vs core atual
// (faltantes / stale por source_hash / órfãs). Read-only — nunca escreve.
//
// status SEM dir inclui as linhas dos locales EMBARCADOS (en, pt-BR —
// paridade garantida pelo teste duro); com dir, acrescenta os pacotes
// descobertos no diretório. diff resolve o locale do diretório quando
// preciso de arquivo; locales embarcados diferem direto do catálogo
// efetivo (embed + override externo por env).
package i18n

import (
	"fmt"
	"strings"
)

// StatusReport — o JSON do status.
type StatusReport struct {
	Dir     string       `json:"dir,omitempty"` // vazio = só os embarcados
	Locales []LocaleStat `json:"locales"`
}

// DiffReport — o JSON do diff (contrato §9: faltantes / stale / órfãs).
type DiffReport struct {
	Locale    string   `json:"locale"`
	Missing   []string `json:"missing"`         // no EN, ausentes no locale (em fallback EN)
	Stale     []string `json:"stale,omitempty"` // valor EN mudou pós-scaffold (rich com key_hashes)
	Orphan    []string `json:"orphan"`          // no locale, sem base EN
	Staleness string   `json:"staleness"`       // ok | stale | unknown
	Format    string   `json:"format"`          // embedded | legacy-flat | rich
}

// RunStatus computa o status dos locales: os embarcados (en, pt-BR)
// primeiro; depois os pacotes descobertos em dir (quando resolvido).
// Locale opcional limita o escopo (normalizado; desconhecido → erro do
// caller no CLI).
func RunStatus(dir, locale string) (*StatusReport, error) {
	en := enCatalog()
	rep := &StatusReport{Dir: dir}
	want := ""
	if strings.TrimSpace(locale) != "" {
		w, werr := ExternalLocaleName(locale)
		if werr != nil {
			return nil, werr
		}
		want = w
	}
	addStat := func(st LocaleStat) {
		if want != "" && st.Locale != want {
			return
		}
		rep.Locales = append(rep.Locales, st)
	}
	// embarcados primeiro (en = base; pt-BR = secundário)
	for _, loc := range []string{BaseLocale, "pt-BR"} {
		cat, ok := embeddedCatalog(loc)
		if !ok {
			continue
		}
		addStat(statForEmbedded(loc, cat, en))
	}
	if strings.TrimSpace(dir) != "" {
		packs, err := DiscoverLocales(dir)
		if err != nil {
			return nil, err
		}
		for _, lp := range packs {
			addStat(statForLocale(&lp, en))
		}
	}
	if want != "" && len(rep.Locales) == 0 {
		return nil, fmt.Errorf("%s", T("i18n.err.locale_not_found", locale, dir))
	}
	return rep, nil
}

// statForEmbedded — LocaleStat de um locale do binário (cobertura contra o
// EN efetivo; en contra si mesmo = 100%).
func statForEmbedded(locale string, cat, en map[string]string) LocaleStat {
	lp := LocalePack{Locale: locale, Format: FormatEmbedded, Catalog: cat}
	return statForLocale(&lp, en)
}

// RunDiff computa o delta do locale vs o core atual (EN efetivo). O locale
// embarcado difere direto do catálogo efetivo; os demais vêm do diretório
// (rich OU legacy-flat — compatibilidade inegociável).
func RunDiff(dir, locale string) (*DiffReport, error) {
	en := enCatalog()
	want, werr := ExternalLocaleName(locale)
	if werr != nil {
		return nil, werr
	}
	var (
		cat map[string]string
		st  LocaleStat
	)
	if embedded, ok := embeddedCatalog(want); ok && (isEmbeddedLocale(want) || strings.TrimSpace(dir) == "") {
		cat = embedded
		st = statForEmbedded(want, cat, en)
	} else {
		if strings.TrimSpace(dir) == "" {
			return nil, fmt.Errorf("%s", T("i18n.err.no_locales_dir"))
		}
		packs, err := DiscoverLocales(dir)
		if err != nil {
			return nil, err
		}
		found := false
		for _, lp := range packs {
			if lp.Locale == want {
				cat, st, found = lp.Catalog, statForLocale(&lp, en), true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("%s", T("i18n.err.locale_not_found", locale, dir))
		}
	}
	rep := &DiffReport{
		Locale:    want,
		Missing:   st.Missing,
		Stale:     st.Stale,
		Orphan:    st.Extra,
		Staleness: st.Staleness,
		Format:    st.Format,
	}
	if rep.Missing == nil {
		rep.Missing = []string{}
	}
	if rep.Orphan == nil {
		rep.Orphan = []string{}
	}
	return rep, nil
}

// Human — render textual do status (o JSON é o próprio struct).
func (r *StatusReport) Human() string {
	var b strings.Builder
	if r.Dir != "" {
		b.WriteString(T("i18n.status.human_header", r.Dir))
	} else {
		b.WriteString(T("i18n.status.human_header_embedded"))
	}
	for _, st := range r.Locales {
		b.WriteString(T("i18n.status.human_row", st.Locale, st.Format, st.Keys, st.Coverage*100, len(st.Missing), len(st.Extra), st.Staleness))
	}
	return b.String()
}

// Human — render textual do diff.
func (r *DiffReport) Human() string {
	var b strings.Builder
	b.WriteString(T("i18n.diff.human_header", r.Locale, r.Format))
	b.WriteString(T("i18n.diff.human_missing", len(r.Missing)))
	if len(r.Missing) > 0 {
		b.WriteString("  " + strings.Join(r.Missing, ", ") + "\n")
	}
	b.WriteString(T("i18n.diff.human_orphan", len(r.Orphan)))
	if len(r.Orphan) > 0 {
		b.WriteString("  " + strings.Join(r.Orphan, ", ") + "\n")
	}
	b.WriteString(T("i18n.diff.human_stale", len(r.Stale), r.Staleness))
	if len(r.Stale) > 0 {
		b.WriteString("  " + strings.Join(r.Stale, ", ") + "\n")
	}
	return b.String()
}
