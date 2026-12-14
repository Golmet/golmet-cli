// Conteúdo FULL do workflow (L1) — registry.yaml + coredata/full embutidos
// no binário (junto com a zona MINIMUM em coredata/minimum, re-enraizada
// por skills_embed.go). go:embed não sobe diretórios, então coredata/
// vive na raiz. `golmet install --full` renderiza este FS para o engine
// alvo e materializa agents/ + skills/ no config (com proveniência por
// arquivo no manifest — modelo de camadas DR-021).
package golmet

import (
	"embed"
	"io/fs"
)

//go:embed all:coredata
var coredataFS embed.FS

// CoreDataFS devolve o FS com coredata/registry.yaml + coredata/full/.
func CoreDataFS() fs.FS { return coredataFS }
