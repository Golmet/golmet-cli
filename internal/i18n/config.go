// `golmet i18n config` / gm_i18n_config — escrita VALIDADA da seção i18n
// no golmet.yaml do workspace (DESIGN-GO-I18N-CONFIG §5-§6, ARCHITECTURE
// -I18N §9 row gm_i18n_config).
//
// Âncora de escrita: o PRIMEIRO golmet.yaml subindo do dir base (§5:
// "produto se existir, senão o container — mesma regra do walk-up"). É a
// âncora POSICIONAL, diferente da âncora de leitura (workspace.go D1,
// primeiro yaml COM i18n.locale): gravar no produto é o que cria o
// override pontual; gravar no container é o default da org. O walk-up de
// leitura NÃO serve de âncora de escrita — escrever no yaml que herda
// mudaria o default da org em vez do produto.
//
// D3 na escrita: a leitura de locale sem catálogo é en silencioso
// (workspace.go), mas a ESCRITA recusa com remediação — gravar um locale
// que o runtime não consegue servir é o bug que a tool existe para evitar
// (o yaml mentiria sobre a capacidade do binário).
//
// Ordem das recusas (a mais fundamental primeiro): yaml da âncora
// inutilizável → catálogo do locale indisponível/vazio → seção existente
// sem confirm. Uma gravação nunca nasce pela metade: TODA recusa acontece
// antes do primeiro write.
//
// Validação de catálogo (§5, ordem do runtime §7): embedded en/pt-BR →
// i18n.source (a sendo gravada, depois a já declarada) → dir de locales
// env/packs; primeiro achado vence, cobertura reportada; catálogo ausente
// ou vazio (0 keys, cobertura 0) → recusa.
//
// artifact_locale NÃO valida catálogo: é a dimensão de idioma de ARTEFATO
// (D2 — R2 semeia quando o delegador não especifica), não a de interface;
// qualquer código BCP47-formato é legítimo. O choke point
// (ExternalLocaleName) valida o FORMATO dos dois códigos.
//
// A edição é cirúrgica por yaml.Node: as demais keys, comentários e
// estilo do documento ficam intocados; saída UTF-8 sem BOM, LF (IMP-096).
package i18n

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

// Sentinels das recusas (errors.Is): o CLI mapeia para exit 2 com a
// mensagem; o MCP espelha as mensagens de confirm (padrão do scaffold).
var (
	ErrConfigNothing    = errors.New("nothing to write")
	ErrConfigNoYaml     = errors.New("workspace yaml not found")
	ErrConfigYamlBad    = errors.New("workspace yaml unusable")
	ErrConfigSection    = errors.New("i18n section exists")
	ErrConfigCatalog    = errors.New("locale catalog unavailable")
	ErrConfigWriteFresh = errors.New("written section failed the fresh read")
)

// ConfigOptions — flags do CLI / params da tool MCP. Dir vazio = dir base
// atual (sticky CWD — wsBaseDir; o CLI não chdir e o MCP ancora o workspace
// root na sessão). LocalesDir é o dir de catálogos RESOLVIDO pelo caller
// (flag > env > packs — mesmo contrato de LintOptions.Dir); vazio = só
// embedded + sources.
type ConfigOptions struct {
	Dir            string
	Locale         string
	ArtifactLocale string
	Source         string
	Clear          bool // --clear: remove a seção (CLI-only; MCP não expõe)
	Confirm        bool // --confirm: autoriza sobrescrever seção existente
	LocalesDir     string
}

// ConfigReport — o que foi escrito (JSON + base do human). Locale/
// ArtifactLocale/Source vêm do READ-BACK fresco do arquivo (o que ficou
// gravado de verdade, incluindo os campos preservados); Preserved lista os
// campos da seção que o confirm manteve (não estavam sendo gravados);
// Absent marca o clear idempotente em seção que já estava ausente.
type ConfigReport struct {
	Path           string   `json:"path"`
	Cleared        bool     `json:"cleared,omitempty"`
	Absent         bool     `json:"absent,omitempty"`
	Locale         string   `json:"locale,omitempty"`
	ArtifactLocale string   `json:"artifact_locale,omitempty"`
	Source         string   `json:"source,omitempty"`
	Preserved      []string `json:"preserved,omitempty"`
	Format         string   `json:"format,omitempty"`   // embedded | legacy-flat | rich
	Keys           int      `json:"keys,omitempty"`     // keys do catálogo encontrado
	Coverage       float64  `json:"coverage,omitempty"` // cobertura vs EN
}

// configCatalog — o achado da validação de catálogo (o que o runtime
// serviria para o locale).
type configCatalog struct {
	Format   string
	Keys     int
	Coverage float64
}

// Config executa a escrita validada. Recusas (nunca grava parcialmente):
// nada a fazer; sem golmet.yaml no walk-up; yaml da âncora inutilizável;
// locale sem catálogo (ou vazio); seção existente sem confirm.
func Config(opts ConfigOptions) (*ConfigReport, error) {
	loc := strings.TrimSpace(opts.Locale)
	art := strings.TrimSpace(opts.ArtifactLocale)
	src := strings.TrimSpace(opts.Source)
	if !opts.Clear && loc == "" && art == "" && src == "" {
		return nil, fmt.Errorf("%w: %s", ErrConfigNothing, T("i18n.err.config_nothing"))
	}
	// choke point do engine: normaliza E valida o formato dos códigos
	// (LocaleNameError — mensagem localizada lazy, mesma recusa do scaffold).
	if loc != "" {
		l, lerr := ExternalLocaleName(loc)
		if lerr != nil {
			return nil, lerr
		}
		loc = l
	}
	if art != "" {
		a, aerr := ExternalLocaleName(art)
		if aerr != nil {
			return nil, aerr
		}
		art = a
	}
	base := strings.TrimSpace(opts.Dir)
	if base == "" {
		base = wsBaseDir()
	}
	yamlPath, ok := findWorkspaceYaml(base)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrConfigNoYaml, T("i18n.err.config_no_yaml", base))
	}
	// o documento da âncora é lido UMA vez: a usabilidade vem antes de
	// qualquer recusa semântica (catálogo/confirm) — yaml quebrado não
	// continua para validação que não vai poder gravar nele mesmo assim.
	root, rerr := readYamlDocument(yamlPath)
	if rerr != nil {
		return nil, rerr
	}
	doc := root.Content[0] // readYamlDocument garante mapping
	rep := &ConfigReport{Path: yamlPath}

	// --clear: remove a seção (volta ao comportamento por env/OS). Seção
	// ausente = no-op idempotente (o segundo clear é tão legítimo quanto o
	// primeiro); remoção em seção existente é destrutiva → exige confirm.
	if opts.Clear {
		if mappingValue(doc, "i18n") == nil {
			rep.Absent = true
			return rep, nil
		}
		if !opts.Confirm {
			return nil, fmt.Errorf("%w: %s", ErrConfigSection, T("i18n.err.config_clear_confirm", yamlPath))
		}
		removeMappingPair(doc, "i18n")
		if err := writeYamlDocument(yamlPath, root); err != nil {
			return nil, err
		}
		rep.Cleared = true
		return rep, nil
	}

	// validação D3 da escrita — ANTES do gate de confirm: não se pede
	// confirmação de uma gravação que já nasce inválida.
	if loc != "" {
		cat, cerr := resolveConfigCatalog(loc, src, wsDir(yamlPath), strings.TrimSpace(opts.LocalesDir))
		if cerr != nil {
			return nil, cerr
		}
		rep.Format, rep.Keys, rep.Coverage = cat.Format, cat.Keys, cat.Coverage
	}

	// gate de idempotência: seção existente sem confirm → recusa.
	if mappingValue(doc, "i18n") != nil && !opts.Confirm {
		return nil, fmt.Errorf("%w: %s", ErrConfigSection, T("i18n.err.config_exists_confirm", yamlPath))
	}

	set := make(map[string]string, 3)
	if loc != "" {
		set["locale"] = loc
	}
	if art != "" {
		set["artifact_locale"] = art
	}
	if src != "" {
		set["source"] = src
	}
	preserved, merr := mergeI18nSection(doc, yamlPath, set)
	if merr != nil {
		return nil, merr
	}
	if err := writeYamlDocument(yamlPath, root); err != nil {
		return nil, err
	}
	rep.Preserved = preserved
	// read-back de defesa (workspace.go: "gm_i18n_config grava o yaml e
	// valida com leitura fresca no mesmo processo"): o relatório carrega o
	// que ficou GRAVADO de verdade — campos novos + preservados.
	w, ok := readWorkspaceI18nFile(wsDir(yamlPath))
	if !ok || (set["locale"] != "" && w.Locale != set["locale"]) {
		return nil, fmt.Errorf("%w: %s", ErrConfigWriteFresh, T("i18n.err.config_write_failed", yamlPath))
	}
	rep.Locale, rep.ArtifactLocale, rep.Source = w.Locale, w.ArtifactLocale, w.Source
	return rep, nil
}

// wsDir — o dir do yaml âncora (paths de source são relativos ao
// workspace = ao yaml).
func wsDir(yamlPath string) string {
	return filepath.Dir(yamlPath)
}

// findWorkspaceYaml — o PRIMEIRO golmet.yaml subindo de startDir (a âncora
// de ESCRITA, §5). Diferente do walk-up de leitura: yaml quebrado ou sem
// seção NÃO pula para cima — o yaml mais próximo é a configuração do
// workspace; se estiver inutilizável a recusa aponta para ele (nunca
// escreve num yaml mais distante por surpresa).
func findWorkspaceYaml(startDir string) (string, bool) {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		dir = startDir
	}
	for {
		p := filepath.Join(dir, "golmet.yaml")
		if fi, serr := os.Stat(p); serr == nil && !fi.IsDir() {
			return p, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false // raiz (volume) — fim do walk
		}
		dir = parent
	}
}

// resolveConfigCatalog — onde o catálogo do locale está disponível, na
// ordem que o runtime serviria (§7: embedded base → i18n.source override →
// dir de locales env/packs). Primeiro achado vence. Recusa com remediação
// quando nada é encontrado (ErrConfigCatalog) ou o catálogo achado está
// vazio (0 keys — cobertura 0, o runtime só serviria fallback EN).
func resolveConfigCatalog(loc, newSource, wsDir, localesDir string) (configCatalog, error) {
	en := enCatalog()
	// embedded = VIVE NO BINÁRIO (en, pt-BR — isEmbeddedLocale resolve por
	// nome canônico). O embeddedCatalog sozinho NÃO serve de gate aqui: o
	// mapa de catálogos também contém os locales do dir externo (env), e
	// tratar um catálogo de dir como "embedded" mentiria o formato no
	// relatório — os de dir são descobertos por DiscoverLocales abaixo.
	if isEmbeddedLocale(loc) {
		if cat, ok := embeddedCatalog(loc); ok {
			return catalogFromStat(statForEmbedded(loc, cat, en))
		}
	}
	// dirs de catálogo em ordem: a source sendo gravada (o declarado mais
	// específico), a source já declarada no workspace (o override ativo),
	// e o dir de locales resolvido pelo caller (env > packs).
	var (
		dirs    []string
		checked []string
	)
	if newSource != "" {
		dirs = append(dirs, resolveWsPath(wsDir, newSource))
	}
	if w := ResolveWorkspaceI18n(wsDir); w.Source != "" && strings.TrimSpace(w.Source) != newSource {
		dirs = append(dirs, resolveWsPath(wsDir, w.Source))
	}
	if localesDir != "" {
		dirs = append(dirs, localesDir)
	}
	for _, d := range dirs {
		checked = append(checked, d)
		packs, derr := DiscoverLocales(d)
		if derr != nil {
			continue // dir inexistente/ilegível = fonte skipada (fail-open da leitura)
		}
		for _, lp := range packs {
			if lp.Locale == loc {
				return catalogFromStat(statForLocale(&lp, en))
			}
		}
	}
	return configCatalog{}, fmt.Errorf("%w: %s", ErrConfigCatalog,
		T("i18n.err.config_catalog_missing", loc, strings.Join(checked, ", "), loc, loc))
}

// catalogFromStat — o recorte do LocaleStat que a validação reporta; o
// corte de cobertura (§5 "cobertura ≥ 1") é keys == 0 → recusa.
func catalogFromStat(st LocaleStat) (configCatalog, error) {
	cat := configCatalog{Format: st.Format, Keys: st.Keys, Coverage: st.Coverage}
	if st.Keys == 0 {
		return cat, fmt.Errorf("%w: %s", ErrConfigCatalog, T("i18n.err.config_catalog_empty", st.Locale))
	}
	return cat, nil
}

// resolveWsPath resolve um path de i18n.source contra o dir do workspace:
// absoluto = como está; relativo = relativo ao yaml âncora (§2: "path
// relativo ao workspace").
func resolveWsPath(base, p string) string {
	if filepath.IsAbs(p) {
		return filepath.Clean(p)
	}
	return filepath.Join(base, p)
}

// mergeI18nSection grava os campos de set dentro do mapping da seção i18n
// (cria a seção ausente; com confirm a seção existente é MERGEada — campos
// não passados e fields desconhecidos/futuros ficam intocados). Devolve os
// campos preservados. Mutação em memória — a emissão é do chamador
// (writeYamlDocument uma única vez por operação).
func mergeI18nSection(doc *yaml.Node, path string, set map[string]string) ([]string, error) {
	sec := mappingValue(doc, "i18n")
	if sec == nil {
		key := &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: "i18n"}
		sec = &yaml.Node{Kind: yaml.MappingNode, Tag: "!!map"}
		doc.Content = append(doc.Content, key, sec)
	}
	if sec.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%w: %s", ErrConfigYamlBad,
			T("i18n.err.config_yaml_unusable", path, errors.New("i18n section is not a mapping")))
	}
	for _, f := range []string{"locale", "artifact_locale", "source"} {
		v, ok := set[f]
		if !ok {
			continue
		}
		if node := mappingValue(sec, f); node != nil {
			node.Tag, node.Kind, node.Value, node.Style = "!!str", yaml.ScalarNode, v, 0
		} else {
			sec.Content = append(sec.Content,
				&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: f},
				&yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: v},
			)
		}
	}
	preserved := []string{}
	for i := 0; i+1 < len(sec.Content); i += 2 {
		if _, being := set[sec.Content[i].Value]; !being {
			preserved = append(preserved, sec.Content[i].Value)
		}
	}
	return preserved, nil
}

// readYamlDocument lê o golmet.yaml como árvore de nós (BOM tolerado na
// leitura — o mesmo tratamento do walk-up; a ESCRITA sempre sai sem BOM).
// O documento vazio vira mapping novo; documento não-mapping → recusa
// (yaml inutilizável para a âncora de escrita).
func readYamlDocument(path string) (*yaml.Node, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var root yaml.Node
	if uerr := yaml.Unmarshal(bytes.TrimPrefix(data, []byte("\uFEFF")), &root); uerr != nil {
		return nil, fmt.Errorf("%w: %s", ErrConfigYamlBad, T("i18n.err.config_yaml_unusable", path, uerr))
	}
	if root.Kind == 0 || len(root.Content) == 0 {
		return &yaml.Node{Kind: yaml.DocumentNode,
			Content: []*yaml.Node{{Kind: yaml.MappingNode, Tag: "!!map"}}}, nil
	}
	if root.Kind != yaml.DocumentNode || root.Content[0].Kind != yaml.MappingNode {
		return nil, fmt.Errorf("%w: %s", ErrConfigYamlBad,
			T("i18n.err.config_yaml_unusable", path, errors.New("root is not a mapping")))
	}
	return &root, nil
}

// writeYamlDocument emite a árvore de volta: indent 2 (formato do
// workspace), UTF-8 sem BOM, LF, modo do arquivo preservado (0o644 em
// arquivo novo — inalcançável: a âncora sempre existe).
func writeYamlDocument(path string, root *yaml.Node) error {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(root); err != nil {
		return err
	}
	if err := enc.Close(); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if fi, serr := os.Stat(path); serr == nil {
		mode = fi.Mode().Perm()
	}
	return os.WriteFile(path, buf.Bytes(), mode)
}

// removeMappingPair remove o par key/value de name do mapping n (true =
// removido).
func removeMappingPair(n *yaml.Node, name string) bool {
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == name {
			n.Content = append(n.Content[:i], n.Content[i+2:]...)
			return true
		}
	}
	return false
}

// mappingValue devolve o value node da key name no mapping n (nil = ausente)
// — em mapping YAML, Content é [k1, v1, k2, v2, ...].
func mappingValue(n *yaml.Node, name string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == name {
			return n.Content[i+1]
		}
	}
	return nil
}

// Human — render textual do config (o JSON é o próprio struct).
func (r *ConfigReport) Human() string {
	var b strings.Builder
	if r.Absent {
		b.WriteString(T("i18n.config.human_cleared_absent", r.Path))
		return b.String()
	}
	if r.Cleared {
		b.WriteString(T("i18n.config.human_cleared", r.Path))
	} else {
		b.WriteString(T("i18n.config.human_done", r.Path))
	}
	if r.Locale != "" {
		b.WriteString(T("i18n.config.human_field", "locale", r.Locale))
	}
	if r.ArtifactLocale != "" {
		b.WriteString(T("i18n.config.human_field", "artifact_locale", r.ArtifactLocale))
	}
	if r.Source != "" {
		b.WriteString(T("i18n.config.human_field", "source", r.Source))
	}
	for _, k := range r.Preserved {
		b.WriteString(T("i18n.config.human_kept", k))
	}
	if r.Format != "" {
		b.WriteString(T("i18n.config.human_catalog", r.Locale, r.Format, r.Keys, r.Coverage*100))
	}
	return b.String()
}
