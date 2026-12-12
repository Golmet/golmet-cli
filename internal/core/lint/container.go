// Checks do CONTAINER de organização (METHODOLOGY §2) — consumidos pelo Run
// quando o golmet.yaml declara container: true. Fonte da estrutura
// canônica: internal/core/container (compartilhada com o doctor). O
// workspace-produto (golmet.yaml sem container) segue pelos checks
// existentes como hoje.
package lint

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/Golmet/golmet-cli/internal/core/container"
	"github.com/Golmet/golmet-cli/internal/i18n"
)

// lintL7Container — estrutura canônica do CONTAINER: products declarados
// existem no disco (stale = error), dirs de produto não declarados =
// warning (workspace órfão ou pasta perdida), base canônica
// (CONSTITUTION.md/INDEX.md) presente, artefato org-level solto na raiz =
// warning com remediação (docs/ é o hub).
func lintL7Container(rep *Report, ws string, st *container.Structure) {
	structErr := func(file, desc, fix string) {
		rep.Findings = append(rep.Findings, Finding{Check: "L7", Severity: "error", File: file, Description: desc, Fix: fix})
	}
	structWarn := func(file, desc, fix string) {
		rep.Findings = append(rep.Findings, Finding{Check: "L7", Severity: "warning", File: file, Description: desc, Fix: fix})
	}
	for _, p := range st.MissingProducts {
		structErr(p, i18n.T("lint.l7_container_missing_product"),
			i18n.T("lint.l7_container_missing_product_fix"))
	}
	for _, d := range st.UndeclaredDirs {
		switch d {
		case "docs":
			structWarn(d, i18n.T("lint.l7_container_docs"),
				i18n.T("lint.l7_container_docs_fix"))
		case "meetings", "migrations":
			structWarn(d, i18n.T("lint.l7_container_legacy_zone", d),
				i18n.T("lint.l7_container_legacy_zone_fix", d))
		default:
			structWarn(d, i18n.T("lint.l7_container_undeclared_dir"),
				i18n.T("lint.l7_container_undeclared_dir_fix"))
		}
	}
	for _, f := range st.MissingCanonical {
		structWarn(f, i18n.T("lint.l7_container_missing_canonical"),
			i18n.T("lint.l7_container_missing_canonical_fix"))
	}
	for _, f := range st.LooseMDs {
		structWarn(f, i18n.T("lint.l7_container_loose_md"),
			i18n.T("lint.l7_container_loose_md_fix"))
	}
}

// lintL1Container — referências mortas na CAMADA DE NAVEGAÇÃO do
// container: canônicos da raiz (CONSTITUTION.md, INDEX.md, README.md) +
// `docs/` legado (transição M18). A zona de trabalho `.golmet/` (M19)
// NÃO é varrida — skip declarado: trabalho temporário do kit
// (meetings/, migrations/), não camada de navegação; os `*.md`
// org-level SOLTOS na raiz também ficam fora (o L7 já aponta a
// movimentação para `.golmet/`). Candidatos resolvem contra [dir do
// arquivo, raiz do container, CONFIG ROOT do engine] — o config entra
// quando conhecido (--engine/--home): docs do container citam o runtime
// do agente (ex.: `profile/client-profile.md` existe em
// `~/.config/opencode/profile/`) e não são refs mortas. A isenção de
// store é POR CANDIDATO: refs ancoradas no container legado (`docs/`)
// são verificáveis; as demais stores de workspace de produto (incl.
// `meetings/`, `migrations/` — agora dentro da zona) permanecem isentas.
func lintL1Container(rep *Report, ws, configRoot string) {
	var rels []string
	for _, f := range []string{"CONSTITUTION.md", "INDEX.md", "README.md"} {
		if fileExists(filepath.Join(ws, f)) {
			rels = append(rels, f)
		}
	}
	rels = append(rels, mdFilesRecursive(ws, "docs")...)
	for _, rel := range rels {
		fpath := filepath.Join(ws, filepath.FromSlash(rel))
		roots := []string{filepath.Dir(fpath), ws}
		if configRoot != "" {
			roots = append(roots, configRoot)
		}
		checkMDRefs(rep, rel, fpath, roots, nil, containerAnchoredStoreExempt)
	}
}

// containerAnchoredStoreExempt — no container, uma ref de store é ISENTA
// quando NÃO é ancorada no container: o prefixo `docs/` (legado M18,
// transição) aponta para arquivos próprios → verificado; as demais
// stores de workspace de produto (`meetings/`, `migrations/` — agora
// dentro da zona `.golmet/` — e as demais) são citadas por design →
// isentas (mesma política do kit).
func containerAnchoredStoreExempt(cand string) bool {
	seg := cand
	if i := strings.Index(seg, "/"); i >= 0 {
		seg = seg[:i]
	}
	if seg == "docs" {
		return false // ancorada no container legado — verificável
	}
	return true
}

// mdFilesRecursive — *.md sob root/sub em QUALQUER profundidade (salta
// dirs ocultos); rel ao root, slash.
func mdFilesRecursive(root, sub string) []string {
	dir := filepath.Join(root, filepath.FromSlash(sub))
	var out []string
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		if rel, rerr := filepath.Rel(root, p); rerr == nil {
			out = append(out, filepath.ToSlash(rel))
		}
		return nil
	})
	return out
}
