package settings

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

const ConfigFile = "config.yaml"

func directory() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".argless"), nil
}

// Document keeps the original YAML nodes so editing one setting preserves
// other keys, comments, and scalar styles.
type Document struct{ root *yaml.Node }

func parse(data []byte) (*Document, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var doc yaml.Node
	if err := dec.Decode(&doc); err != nil {
		return nil, err
	}
	if len(doc.Content) != 1 || doc.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("expected a YAML mapping")
	}
	if dec.Decode(new(yaml.Node)) != io.EOF {
		return nil, errors.New("expected a single YAML document")
	}
	return &Document{doc.Content[0]}, nil
}

func load(name string, dest any) (*Document, bool, error) {
	dir, err := directory()
	if err != nil {
		return nil, false, err
	}
	path := filepath.Join(dir, name)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return &Document{&yaml.Node{Kind: yaml.MappingNode}}, false, nil
	}
	if err != nil {
		return nil, false, err
	}
	doc, err := parse(data)
	if err == nil {
		err = doc.root.Decode(dest)
	}
	if err != nil {
		return nil, false, fmt.Errorf("%s: %w", path, err)
	}
	return doc, true, nil
}

func Read(name string, dest any) (bool, error) {
	_, found, err := load(name, dest)
	return found, err
}

func LoadConfig(cfg *Config) (*Document, error) {
	doc, _, err := load(ConfigFile, cfg)
	return doc, err
}

func (d *Document) index(key string) int {
	for i := 0; i < len(d.root.Content); i += 2 {
		if d.root.Content[i].Value == key {
			return i
		}
	}
	return -1
}

func (d *Document) Has(key string) bool { return d.index(key) >= 0 }

func (d *Document) Delete(key string) {
	if i := d.index(key); i >= 0 {
		d.root.Content = append(d.root.Content[:i], d.root.Content[i+2:]...)
	}
}

func (d *Document) Set(key string, value any) error {
	var node yaml.Node
	if err := node.Encode(value); err != nil {
		return err
	}
	if i := d.index(key); i >= 0 {
		old := d.root.Content[i+1]
		node.HeadComment, node.LineComment, node.FootComment = old.HeadComment, old.LineComment, old.FootComment
		if old.Kind == yaml.ScalarNode && old.Tag == node.Tag {
			node.Style = old.Style
		}
		d.root.Content[i+1] = &node
	} else {
		d.root.Content = append(d.root.Content, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: key}, &node)
	}
	return nil
}

func (d *Document) SetDebug(key string, value bool) error {
	i := d.index("debug")
	if i < 0 || d.root.Content[i+1].ShortTag() == "!!null" {
		return d.Set("debug", map[string]bool{key: value})
	}
	nested := &Document{d.root.Content[i+1]}
	if nested.root.Kind != yaml.MappingNode {
		return errors.New("debug must be a YAML mapping")
	}
	return nested.Set(key, value)
}

func (d *Document) encode() ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(d.root); err != nil {
		return nil, err
	}
	if err := enc.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func SaveConfig(doc *Document) error {
	dir, err := directory()
	if err != nil {
		return err
	}
	data, err := doc.encode()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".argless-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), filepath.Join(dir, ConfigFile))
}
