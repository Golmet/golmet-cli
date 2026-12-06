// i18n.go — seção i18n do doctor (ARCHITECTURE-I18N §9: "gm_doctor ganha
// seção i18n"; §11: semântica soft da família S-rules). Para cada dir de
// locales descoberto (env GOLMET_EXTRA_LOCALES_DIR/alias + o glob
// packs/*/i18n/cli sob a raiz do config do engine), reporta por locale:
// cobertura vs EN, staleness (source_hash do manifest), nº de keys e
// presença de manifest — via o MESMO engine do `golmet i18n status`
// (i18n.RunStatus: mesmo binário nas duas superfícies, resultados não
// divergem). SOFT por design: os findings são consultivos — OK/Warn,
// NUNCA Fail; o gate duro mora no `golmet i18n lint`.
//
// A resolução de dirs replica MINIMAMENTE o resolveI18nDir do CLI: importar
// internal/cli é ciclo (cli→doctor) e core/install importa doctor — o
// contrato (env → glob de packs) é pequeno e estável; qualquer divergência
// futura é bug de cópia, não de design.
package doctor

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/Golmet/golmet-cli/internal/i18n"
)

// i18nFormatEmbedded — formato dos locales EMBARCADOS no StatusReport do
// engine (en/pt-BR vivem no binário, não em dir descoberto): a seção do
// doctor reporta só os pacotes EXTERNOS (o paridade dos embarcados é
// garantida pelo teste duro do engine — não é doença de máquina).
const i18nFormatEmbedded = "embedded"

// I18nLocaleStatus — o subset do LocaleStat do engine que a seção promete:
// cobertura, staleness, nº de keys, presença de manifest (format rich).
type I18nLocaleStatus struct {
	Locale    string  `json:"locale"`
	Format    string  `json:"format"` // legacy-flat | rich (embarcados ficam fora)
	Keys      int     `json:"keys"`
	Coverage  float64 `json:"coverage"`  // 0..1 vs EN
	Staleness string  `json:"staleness"` // ok | stale | unknown
	Manifest  bool    `json:"manifest"`  // manifest rich presente ao lado do catálogo
}

// I18nDirStatus — um dir de locales descoberto + o estado dos seus locales.
type I18nDirStatus struct {
	Dir     string             `json:"dir"`
	Locales []I18nLocaleStatus `json:"locales"`
}

// I18nSection — seção estruturada do relatório (JSON do doctor). nil =
// nenhum dir descoberto (check não roda — compatibilidade com chamadas
// workspace-only sem env e sem engine-config).
type I18nSection struct {
	Dirs []I18nDirStatus `json:"dirs,omitempty"`
}

// dirExists — path existe e é diretório (helper local do doctor).
func dirExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

// discoverI18nDirs — os dirs de locales da máquina: primeira env não-vazia
// (GOLMET_EXTRA_LOCALES_DIR → alias GOLMET_LOCALES_DIR) + o glob
// packs/*/i18n/cli sob a raiz do config do engine (quando conhecida).
// Dedup por path limpo, ordem estável, dirs inexistentes descartados.
func discoverI18nDirs(engineConfigRoot string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(dir string) {
		if strings.TrimSpace(dir) == "" {
			return
		}
		dir = filepath.Clean(dir)
		if seen[dir] || !dirExists(dir) {
			return
		}
		seen[dir] = true
		out = append(out, dir)
	}
	for _, k := range []string{i18n.EnvExtraLocalesDir, i18n.EnvLocalesDir} {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			add(v)
			break
		}
	}
	if engineConfigRoot != "" {
		matches, _ := filepath.Glob(filepath.Join(engineConfigRoot, "packs", "*", "i18n", "cli"))
		sort.Strings(matches)
		for _, m := range matches {
			if fi, serr := os.Stat(m); serr == nil && fi.IsDir() {
				add(m)
			}
		}
	}
	return out
}

// addI18nCheck roda a seção: 1 linha por dir descoberto (item "i18n") + a
// seção estruturada no relatório. Sem dir descoberto, o check não roda
// (silêncio — máquina sem locales extras não ganha ruído).
func (r *Report) addI18nCheck(engineConfigRoot string) {
	dirs := discoverI18nDirs(engineConfigRoot)
	if len(dirs) == 0 {
		return
	}
	sec := &I18nSection{}
	for _, dir := range dirs {
		st, err := i18n.RunStatus(dir, "")
		if err != nil {
			r.add("i18n", Warn, i18n.T("doctor.i18n.unreadable", dir, err.Error()),
				i18n.T("doctor.i18n.fix"))
			continue
		}
		ds := I18nDirStatus{Dir: dir}
		keys, covered, total, missing, stale, noManifest := 0, 0, 0, 0, 0, 0
		var staleNames []string
		for _, ls := range st.Locales {
			if ls.Format == i18nFormatEmbedded {
				continue // embarcados não moram em dir — não é doença de máquina
			}
			manifest := ls.Format == "rich"
			if !manifest {
				noManifest++
			}
			keys += ls.Keys
			covered += ls.Covered
			total += ls.Covered + len(ls.Missing)
			missing += len(ls.Missing)
			if ls.Staleness == "stale" {
				stale++
				staleNames = append(staleNames, ls.Locale)
			}
			ds.Locales = append(ds.Locales, I18nLocaleStatus{
				Locale:    ls.Locale,
				Format:    ls.Format,
				Keys:      ls.Keys,
				Coverage:  ls.Coverage,
				Staleness: ls.Staleness,
				Manifest:  manifest,
			})
		}
		if len(ds.Locales) == 0 {
			continue // dir sem pacote externo (ex.: só overrides.yaml) — sem ruído
		}
		sec.Dirs = append(sec.Dirs, ds)
		sort.Slice(sec.Dirs, func(i, j int) bool { return sec.Dirs[i].Dir < sec.Dirs[j].Dir })
		if missing == 0 && stale == 0 {
			r.add("i18n", OK,
				i18n.T("doctor.i18n.ok", dir, len(ds.Locales), keys, len(ds.Locales)-noManifest, len(ds.Locales)), "")
			continue
		}
		coverage := 0.0
		if total > 0 {
			coverage = float64(covered) / float64(total)
		}
		sort.Strings(staleNames)
		r.add("i18n", Warn,
			i18n.T("doctor.i18n.warn", dir, len(ds.Locales), missing, coverage*100, stale,
				strings.Join(staleNames, ", "), noManifest),
			i18n.T("doctor.i18n.fix"))
	}
	r.I18n = sec
}
