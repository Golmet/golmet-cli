// Package golmet expõe os assets do kit embutidos no binário — o subset
// MINIMUM de skills (METHODOLOGY §2: zona .golmet/ é vendored pelo `golmet
// update`). Package na raiz do módulo porque go:embed não sobe
// diretórios: coredata/ inteiro (full + minimum + registry) vive na raiz
// e é embutido UMA vez, em content_embed.go — este arquivo só re-enraíza
// a zona MINIMUM a partir do mesmo FS.
package golmet

import (
	"io/fs"
)

// SkillsFS devolve o FS com coredata/minimum/gm-*/SKILL.md embutidas
// (subset MINIMUM), re-enraizado para gm-*/SKILL.md na raiz.
func SkillsFS() fs.FS {
	minimum, _ := fs.Sub(coredataFS, "coredata/minimum") // erro impossível: caminho estático garantido pelo embed de coredataFS
	return minimum
}
