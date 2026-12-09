// Package i18n — catálogo de mensagens do kit (EN canônico + locales
// adicionais embutidos). O EN é a fonte única de tradução (pipeline
// gm-i18n-locale): toda mensagem nova nasce em catalog.en.yaml e ganha
// catálogo por locale — pt-BR é o secundário embutido (nunca vive em pack);
// demais locales (de/es/ja) ficam pendentes declarados. O contrato de
// tradução preserva placeholders (%s %d %q) verbatim e em ordem. T faz
// fallback locale → EN → própria key (degradação visível, nunca pânico).
package i18n

import (
	_ "embed"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// EN é o locale canônico (fonte única de tradução e fallback).
const EN = "en"

// PTBR é o secundário embutido (o autor do kit escreve PT-BR).
const PTBR = "pt-BR"

//go:embed catalog.en.yaml
var enYAML []byte

//go:embed catalog.pt-BR.yaml
var ptBRYAML []byte

type catalogFile struct {
	Locale   string            `yaml:"locale"`
	Messages map[string]string `yaml:"messages"`
}

var catalogs = map[string]map[string]string{}

func init() {
	mustLoad(EN, enYAML)
	mustLoad(PTBR, ptBRYAML)
}

func mustLoad(locale string, raw []byte) {
	var c catalogFile
	if err := yaml.Unmarshal(raw, &c); err != nil {
		panic("i18n: catálogo embutido ilegível (" + locale + "): " + err.Error())
	}
	if c.Messages == nil {
		panic("i18n: catálogo " + locale + " sem messages")
	}
	catalogs[locale] = c.Messages
}

// Resolve devolve o locale canônico da sessão: param explícito > env
// GOLMET_LANG > EN. Locale desconhecido → EN (fallback honesto, nunca erro).
func Resolve(requested string) string {
	for _, cand := range []string{requested, os.Getenv("GOLMET_LANG")} {
		if c := canonical(cand); c != "" {
			return c
		}
	}
	return EN
}

// canonical normaliza variantes aceitas (pt_BR, en-US); desconhecido → "".
func canonical(v string) string {
	v = strings.ToLower(strings.TrimSpace(strings.ReplaceAll(v, "_", "-")))
	switch v {
	case "en", "en-us", "en-gb":
		return EN
	case "pt-br":
		return PTBR
	default:
		return ""
	}
}

// T devolve a mensagem da key no locale; sem entrada no locale → EN
// (canônico); sem entrada em EN → a própria key (nunca pânico). Com args,
// formata via Sprintf sobre o template resolvido (placeholders preservados
// pelo contrato de tradução).
func T(locale, key string, args ...any) string {
	msg := lookup(locale, key)
	if msg == "" {
		msg = lookup(EN, key)
	}
	if msg == "" {
		return key
	}
	if len(args) == 0 {
		return msg
	}
	return fmt.Sprintf(msg, args...)
}

func lookup(locale, key string) string {
	if m, ok := catalogs[locale]; ok {
		return m[key]
	}
	return ""
}
