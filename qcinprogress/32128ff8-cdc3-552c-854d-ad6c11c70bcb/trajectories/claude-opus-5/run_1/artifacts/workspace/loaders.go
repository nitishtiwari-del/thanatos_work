package jinja

import "strings"

// Loader loads template sources by name.
type Loader interface {
	getSource(e *Environment, name string) (string, error)
}

type dictLoader struct{ mapping map[string]string }

func (l *dictLoader) getSource(e *Environment, name string) (string, error) {
	if source, ok := l.mapping[name]; ok {
		return source, nil
	}
	return "", templateNotFound(name)
}

// DictLoader loads templates from a map.
func DictLoader(templates map[string]string) Loader {
	m := make(map[string]string, len(templates))
	for k, v := range templates {
		m[k] = v
	}
	return &dictLoader{mapping: m}
}

type functionLoader struct {
	load func(name string) (string, bool)
}

func (l *functionLoader) getSource(e *Environment, name string) (string, error) {
	if source, ok := l.load(name); ok {
		return source, nil
	}
	return "", templateNotFound(name)
}

// FunctionLoader loads templates with a function.
func FunctionLoader(load func(name string) (source string, ok bool)) Loader {
	return &functionLoader{load: load}
}

type choiceLoader struct{ loaders []Loader }

func (l *choiceLoader) getSource(e *Environment, name string) (string, error) {
	for _, sub := range l.loaders {
		source, err := sub.getSource(e, name)
		if err == nil {
			return source, nil
		}
		if !isTemplateNotFound(err) {
			return "", err
		}
	}
	return "", templateNotFound(name)
}

// ChoiceLoader tries each loader in turn.
func ChoiceLoader(loaders ...Loader) Loader {
	return &choiceLoader{loaders: append([]Loader{}, loaders...)}
}

type prefixLoader struct {
	mapping   map[string]Loader
	delimiter string
}

func (l *prefixLoader) getSource(e *Environment, name string) (string, error) {
	prefix, rest, found := strings.Cut(name, l.delimiter)
	if !found {
		return "", templateNotFound(name)
	}
	sub, ok := l.mapping[prefix]
	if !ok {
		return "", templateNotFound(name)
	}
	source, err := sub.getSource(e, rest)
	if err != nil {
		if isTemplateNotFound(err) {
			return "", templateNotFound(name)
		}
		return "", err
	}
	return source, nil
}

// PrefixLoader delegates to loaders by name prefix.
func PrefixLoader(mapping map[string]Loader, delimiter string) Loader {
	m := make(map[string]Loader, len(mapping))
	for k, v := range mapping {
		m[k] = v
	}
	if delimiter == "" {
		delimiter = "/"
	}
	return &prefixLoader{mapping: m, delimiter: delimiter}
}
