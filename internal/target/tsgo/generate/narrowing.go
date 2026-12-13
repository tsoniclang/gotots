package main

import (
	"fmt"
	"os"
	"regexp"
	"strings"
)

var narrowedChild = regexp.MustCompile(`(?m)^export interface (\w+) extends (\w+) \{\s+readonly (\w+): (\w+(?: \| \w+)+);\s*\}`)

func (m *schemaModel) loadNarrowings() error {
	source, err := os.ReadFile(schemaPath(m, "ast.ts"))
	if err != nil {
		return err
	}
	for _, match := range narrowedChild.FindAllStringSubmatch(string(source), -1) {
		name, parent, property := match[1], match[2], match[3]
		index, exists := m.concreteByName[parent]
		if !exists {
			return fmt.Errorf("%s has unknown parent %s", name, parent)
		}
		base := m.nodes[index]
		field := memberNamed(base.Members, exportedName(property))
		if field == nil || !m.memberIsChild(*field) || field.List != "" || len(field.Type) != 1 {
			return fmt.Errorf("%s cannot narrow %s.%s", name, parent, property)
		}
		narrow := *field
		narrow.Owner = name
		narrow.Type = strings.Split(match[4], " | ")
		m.normalizedNodeMember[name] = []member{narrow}
		m.addConcrete(concreteNode{
			Name: name, SchemaName: parent, Kind: base.Kind, Bases: []string{parent},
			Members: base.Members, Constructible: base.Constructible, NarrowedField: field.Name,
		})
	}
	return nil
}
