package main

import (
	"bytes"
	"errors"
	"io"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// splitResources turns a list of resources into one document per resource.
// The list is the whole output, items, or any other value of the
// configuration, like manifests. It returns false for everything else, e.g.
// plain values, a single resource or a stream of documents.
func splitResources(rendered string) (string, bool, error) {
	docs, err := decodeAll(rendered)
	if err != nil {
		return "", false, err
	}
	if len(docs) != 1 {
		return "", false, nil
	}

	var resources []*yaml.Node
	switch root := docs[0].Content[0]; {
	case root.Kind == yaml.SequenceNode:
		resources = root.Content
	case root.Kind != yaml.MappingNode || value(root, "apiVersion") != nil:
		return "", false, nil
	default:
		if items := value(root, "items"); items != nil && items.Kind == yaml.SequenceNode {
			resources = items.Content
			break
		}
		for i := 1; i < len(root.Content); i += 2 {
			if isResourceList(root.Content[i]) {
				resources = append(resources, root.Content[i].Content...)
			}
		}
		if resources == nil {
			return "", false, nil
		}
	}

	var out strings.Builder
	for _, resource := range resources {
		if resource.Tag == "!!null" {
			continue
		}
		content, err := encode(resource)
		if err != nil {
			return "", false, err
		}
		out.WriteString("---\n" + content)
	}
	return out.String(), true, nil
}

func isResourceList(node *yaml.Node) bool {
	isResource := func(n *yaml.Node) bool { return value(n, "apiVersion") != nil && value(n, "kind") != nil }
	return node.Kind == yaml.SequenceNode && slices.ContainsFunc(node.Content, isResource) &&
		!slices.ContainsFunc(node.Content, func(n *yaml.Node) bool { return n.Tag != "!!null" && !isResource(n) })
}

// value returns the value of key, or nil if node is no map with this key.
func value(node *yaml.Node, key string) *yaml.Node {
	if node.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return node.Content[i+1]
		}
	}
	return nil
}

func decodeAll(content string) ([]*yaml.Node, error) {
	var docs []*yaml.Node
	decoder := yaml.NewDecoder(strings.NewReader(content))
	for {
		var doc yaml.Node
		err := decoder.Decode(&doc)
		if errors.Is(err, io.EOF) {
			return docs, nil
		}
		if err != nil {
			return nil, err
		}
		docs = append(docs, &doc)
	}
}

func encode(node *yaml.Node) (string, error) {
	var out bytes.Buffer
	encoder := yaml.NewEncoder(&out)
	encoder.SetIndent(2)
	if err := encoder.Encode(node); err != nil {
		return "", err
	}
	return out.String(), encoder.Close()
}
