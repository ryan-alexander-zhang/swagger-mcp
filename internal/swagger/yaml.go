package swagger

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type yamlFrame struct {
	indent        int
	container     any
	pendingKey    string
	pendingIndent int
}

func parseYAML(data []byte) (map[string]any, error) {
	lines := strings.Split(string(data), "\n")
	root := map[string]any{}
	stack := []yamlFrame{{indent: -1, container: root}}

	for _, rawLine := range lines {
		line := stripComment(rawLine)
		if strings.TrimSpace(line) == "" {
			continue
		}
		indent := countIndent(line)
		content := strings.TrimSpace(line)

		for len(stack) > 1 && indent <= stack[len(stack)-1].indent {
			stack = stack[:len(stack)-1]
		}

		parent := &stack[len(stack)-1]
		if parent.pendingKey != "" && indent > parent.indent {
			var child any
			if strings.HasPrefix(content, "-") {
				child = []any{}
			} else {
				child = map[string]any{}
			}
			if m, ok := parent.container.(map[string]any); ok {
				m[parent.pendingKey] = child
				parent.pendingKey = ""
				stack = append(stack, yamlFrame{indent: parent.pendingIndent, container: child})
				parent = &stack[len(stack)-1]
			}
		}

		if strings.HasPrefix(content, "-") {
			itemContent := strings.TrimSpace(strings.TrimPrefix(content, "-"))
			list, ok := parent.container.([]any)
			if !ok {
				return nil, fmt.Errorf("unexpected list item: %s", content)
			}
			if itemContent == "" {
				item := map[string]any{}
				list = append(list, item)
				parent.container = list
				stack[len(stack)-1].container = list
				stack = append(stack, yamlFrame{indent: indent, container: item})
				continue
			}
			if strings.Contains(itemContent, ":") {
				key, value := splitKeyValue(itemContent)
				item := map[string]any{}
				if value == "" {
					item[key] = nil
					list = append(list, item)
					parent.container = list
					stack[len(stack)-1].container = list
					stack = append(stack, yamlFrame{indent: indent, container: item, pendingKey: key, pendingIndent: indent})
					continue
				}
				item[key] = parseScalar(value)
				list = append(list, item)
				parent.container = list
				stack[len(stack)-1].container = list
				stack = append(stack, yamlFrame{indent: indent, container: item})
				continue
			}
			list = append(list, parseScalar(itemContent))
			parent.container = list
			stack[len(stack)-1].container = list
			continue
		}

		if _, ok := parent.container.(map[string]any); !ok {
			return nil, errors.New("mapping entry outside map")
		}
		key, value := splitKeyValue(content)
		parentMap := parent.container.(map[string]any)
		if value == "" {
			parentMap[key] = nil
			stack[len(stack)-1].pendingKey = key
			stack[len(stack)-1].pendingIndent = indent
			continue
		}
		parentMap[key] = parseScalar(value)
	}

	return root, nil
}

func stripComment(line string) string {
	inSingle := false
	inDouble := false
	for i, r := range line {
		switch r {
		case '\'':
			if !inDouble {
				inSingle = !inSingle
			}
		case '"':
			if !inSingle {
				inDouble = !inDouble
			}
		case '#':
			if !inSingle && !inDouble {
				return line[:i]
			}
		}
	}
	return line
}

func countIndent(line string) int {
	count := 0
	for _, r := range line {
		if r == ' ' {
			count++
			continue
		}
		break
	}
	return count
}

func splitKeyValue(line string) (string, string) {
	parts := strings.SplitN(line, ":", 2)
	key := strings.TrimSpace(parts[0])
	if len(parts) == 1 {
		return key, ""
	}
	value := strings.TrimSpace(parts[1])
	return key, value
}

func parseScalar(value string) any {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
		return strings.Trim(value, "\"")
	}
	if strings.HasPrefix(value, "'") && strings.HasSuffix(value, "'") {
		return strings.Trim(value, "'")
	}
	lower := strings.ToLower(value)
	switch lower {
	case "true":
		return true
	case "false":
		return false
	case "null", "~":
		return nil
	}
	if i, err := strconv.Atoi(value); err == nil {
		return i
	}
	if f, err := strconv.ParseFloat(value, 64); err == nil {
		return f
	}
	return value
}
