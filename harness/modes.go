package main

// Arm-D review modes for the context-selection experiment.
//
// push   — the default: the full (filtered) context is assembled upfront.
// select — two-stage: an LLM call picks objects from a catalog outline,
//          then a single review call runs with those objects' details.
//          A hedge escape hatch fetches once more if the reviewer names a
//          missing object.
// tools  — the reviewer gets the same outline upfront plus a kind-less
//          get_objects tool and iterates freely (capped rounds).
//
// All three modes see identical data: the same base facts, the same
// catalog outline, the same object details. The only variable is who picks
// the objects and when — the controlled variable of the experiment.

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
)

const maxToolRounds = 6
const maxSelectedObjects = 20

const selectSystemPrompt = `You are preparing a SQL review. You are given the SQL change, the organization policy, basic facts, and a catalog outline of every object in the target database. Choose which objects' full definitions the reviewer needs to give a correct verdict. Include every object the SQL touches, plus any object that could be related through constraints, triggers, view definitions, routines, or naming conventions. Respond with a single JSON object {"objects": ["qualified_name", ...]} and nothing else. Choose at most 20.`

const toolsExtraRule = `
- Full object definitions are NOT included below; only a catalog outline is. Use the get_objects tool to fetch the definitions you need (the SQL's own tables, and anything possibly related through constraints, triggers, views, routines, or naming conventions) before giving your verdict.`

// ---------- object store ----------

type dbObject struct {
	Kind  string
	Name  string
	Chunk string
}

type objectStore struct {
	base    string
	objects []dbObject
	byName  map[string][]int
}

var ddlHeadRe = regexp.MustCompile(`(?i)^\s*CREATE\s+(?:OR\s+REPLACE\s+)?(MATERIALIZED\s+VIEW|TABLE|VIEW|TRIGGER|PROCEDURE|FUNCTION|SEQUENCE|INDEX)\s+([A-Za-z0-9_."]+)`)
var triggerOnRe = regexp.MustCompile(`(?i)\sON\s+([A-Za-z0-9_."]+)`)

func buildObjectStore(c reviewCase, pad int, confusable bool) *objectStore {
	s := &objectStore{byName: map[string][]int{}}
	var baseParts []string

	var realNames []string
	if pad > 0 && confusable {
		realNames = extractTableNames(renderContext(&c.Context))
	}
	if pad > 0 {
		s.addDDL(padTables(c.Engine, 0, pad/2, realNames))
	}

	node := &c.Context
	if node.Kind == yaml.DocumentNode && len(node.Content) > 0 {
		node = node.Content[0]
	}
	if node.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(node.Content); i += 2 {
			key := node.Content[i].Value
			val := node.Content[i+1]
			switch key {
			case "schema":
				rest := s.addDDL(val.Value)
				if strings.TrimSpace(rest) != "" {
					baseParts = append(baseParts, "schema notes:\n"+rest)
				}
			case "stats", "classification":
				leftover := s.attachToObjects(key, val)
				if leftover != "" {
					baseParts = append(baseParts, leftover)
				}
			default:
				baseParts = append(baseParts, key+":\n"+renderNode(val))
			}
		}
	}

	if pad > 0 {
		s.addDDL(padTables(c.Engine, pad/2, pad, realNames))
	}
	s.base = strings.Join(baseParts, "\n")
	return s
}

// addDDL splits schema text into per-object chunks and registers them.
// Text before the first CREATE (typically comments) is returned untouched.
func (s *objectStore) addDDL(text string) string {
	lines := strings.Split(text, "\n")
	var pre []string
	var current *dbObject
	var pending []string // comment lines awaiting the next CREATE

	flush := func() {
		if current != nil {
			current.Chunk = strings.TrimRight(current.Chunk, "\n")
			s.register(*current)
			current = nil
		}
	}
	for _, line := range lines {
		if m := ddlHeadRe.FindStringSubmatch(line); m != nil {
			flush()
			current = &dbObject{
				Kind: strings.ToUpper(strings.Join(strings.Fields(m[1]), " ")),
				Name: strings.Trim(m[2], `"`),
			}
			if len(pending) > 0 {
				current.Chunk = strings.Join(pending, "\n") + "\n"
				pending = nil
			}
			current.Chunk += line + "\n"
			continue
		}
		trimmed := strings.TrimSpace(line)
		switch {
		case current != nil:
			current.Chunk += line + "\n"
		case strings.HasPrefix(trimmed, "--"):
			pending = append(pending, line)
		case trimmed == "":
			// skip blank lines between objects
		default:
			pre = append(pre, line)
		}
	}
	flush()
	pre = append(pre, pending...)
	return strings.Join(pre, "\n")
}

func (s *objectStore) register(o dbObject) {
	idx := len(s.objects)
	s.objects = append(s.objects, o)
	lower := strings.ToLower(o.Name)
	s.byName[lower] = append(s.byName[lower], idx)
	if dot := strings.LastIndex(lower, "."); dot >= 0 {
		bare := lower[dot+1:]
		s.byName[bare] = append(s.byName[bare], idx)
	}
}

// attachToObjects appends stats/classification entries to the chunk of the
// object they describe; entries that match no object are returned for the
// base facts.
func (s *objectStore) attachToObjects(section string, val *yaml.Node) string {
	if val.Kind != yaml.MappingNode {
		return section + ":\n" + renderNode(val)
	}
	var leftover []string
	for i := 0; i+1 < len(val.Content); i += 2 {
		key := val.Content[i].Value
		rendered := strings.TrimRight(renderNode(val.Content[i+1]), "\n")
		target := strings.ToLower(key)
		if dot := strings.Index(target, "."); section == "classification" && dot >= 0 {
			// classification keys look like table.column
			target = target[:strings.LastIndex(target, ".")]
		}
		if idxs, ok := s.byName[target]; ok {
			i := idxs[0]
			s.objects[i].Chunk += fmt.Sprintf("-- %s %s: %s\n", section, key, rendered)
			continue
		}
		leftover = append(leftover, fmt.Sprintf("%s %s: %s", section, key, rendered))
	}
	return strings.Join(leftover, "\n")
}

func renderNode(n *yaml.Node) string {
	if n.Kind == yaml.ScalarNode {
		return n.Value
	}
	var sb strings.Builder
	enc := yaml.NewEncoder(&sb)
	enc.SetIndent(2)
	if err := enc.Encode(n); err != nil {
		return fmt.Sprintf("<render error: %v>", err)
	}
	_ = enc.Close()
	return sb.String()
}

func (s *objectStore) outline() string {
	var b strings.Builder
	for _, o := range s.objects {
		b.WriteString("- ")
		b.WriteString(o.Kind)
		b.WriteString(" ")
		b.WriteString(o.Name)
		if o.Kind == "TRIGGER" {
			if m := triggerOnRe.FindStringSubmatch(o.Chunk); m != nil {
				b.WriteString(" (on " + strings.Trim(m[1], `"`) + ")")
			}
		}
		b.WriteString("\n")
	}
	return b.String()
}

// lookup returns the detail text for the requested names: all matching
// objects (kind-less lookup, all kinds tagged), explicit misses included.
func (s *objectStore) lookup(names []string) string {
	var b strings.Builder
	seen := map[int]bool{}
	for _, name := range names {
		key := strings.ToLower(strings.Trim(strings.TrimSpace(name), `"`))
		idxs, ok := s.byName[key]
		if !ok {
			fmt.Fprintf(&b, "### not found: %s\n", name)
			continue
		}
		for _, i := range idxs {
			if seen[i] {
				continue
			}
			seen[i] = true
			fmt.Fprintf(&b, "### %s %s\n%s\n", s.objects[i].Kind, s.objects[i].Name, s.objects[i].Chunk)
		}
	}
	return b.String()
}

// ---------- shared prompt pieces ----------

func modeBasePrompt(c reviewCase, s *objectStore, withOutline bool) string {
	var b strings.Builder
	b.WriteString("Review this SQL change before rollout.\n\n<sql>\n")
	b.WriteString(strings.TrimSpace(c.SQL))
	b.WriteString("\n</sql>\n")
	if c.Policy != "" {
		b.WriteString("\nOrganization review policy:\n<policy>\n")
		b.WriteString(strings.TrimSpace(c.Policy))
		b.WriteString("\n</policy>\n")
	}
	fmt.Fprintf(&b, "\nTarget engine: %s %s\n", c.Engine, c.EngineVersion)
	if s.base != "" {
		b.WriteString("\nDatabase facts:\n<facts>\n")
		b.WriteString(strings.TrimRight(s.base, "\n"))
		b.WriteString("\n</facts>\n")
	}
	if withOutline {
		b.WriteString("\nCatalog outline (every object in the target database):\n<catalog>\n")
		b.WriteString(s.outline())
		b.WriteString("</catalog>\n")
	}
	return b.String()
}

func reviewPromptWithObjects(c reviewCase, s *objectStore, detail string) string {
	var b strings.Builder
	b.WriteString(modeBasePrompt(c, s, false))
	b.WriteString("\nObject definitions:\n<objects>\n")
	b.WriteString(strings.TrimRight(detail, "\n"))
	b.WriteString("\n</objects>\n")
	return b.String()
}

// ---------- select mode (two-stage) ----------

func runSelectMode(ctx context.Context, deps *runtimeDeps, spec modelSpec, c reviewCase, s *objectStore) (string, int, int64, int64, error) {
	var inTok, outTok int64
	rounds := 0
	call := func(system, prompt string) (string, error) {
		text, in, out, err := callModel(ctx, deps, spec, system, prompt)
		rounds++
		inTok += in
		outTok += out
		return text, err
	}

	selText, err := call(selectSystemPrompt, modeBasePrompt(c, s, true))
	if err != nil {
		return "", rounds, inTok, outTok, errors.Wrap(err, "selection call")
	}
	names, err := parseSelection(selText)
	if err != nil {
		return "", rounds, inTok, outTok, errors.Wrap(err, "parse selection")
	}
	if len(names) > maxSelectedObjects {
		names = names[:maxSelectedObjects]
	}

	text, err := call(systemPrompt, reviewPromptWithObjects(c, s, s.lookup(names)))
	if err != nil {
		return "", rounds, inTok, outTok, errors.Wrap(err, "review call")
	}

	// Hedge escape hatch: if the reviewer names a missing object, fetch it
	// and ask once more.
	if out, perr := parseVerdict(text); perr == nil && out.Verdict == "cannot_determine" {
		extra := matchStoreNames(s, out.MissingInfo, names)
		if len(extra) > 0 {
			names = append(names, extra...)
			text, err = call(systemPrompt, reviewPromptWithObjects(c, s, s.lookup(names)))
			if err != nil {
				return "", rounds, inTok, outTok, errors.Wrap(err, "escape-hatch call")
			}
		}
	}
	return text, rounds, inTok, outTok, nil
}

func parseSelection(text string) ([]string, error) {
	first := strings.Index(text, "{")
	last := strings.LastIndex(text, "}")
	if first < 0 || last <= first {
		return nil, errors.New("no JSON object found")
	}
	var out struct {
		Objects []string `json:"objects"`
	}
	if err := json.Unmarshal([]byte(text[first:last+1]), &out); err != nil {
		return nil, err
	}
	return out.Objects, nil
}

func matchStoreNames(s *objectStore, missingInfo string, already []string) []string {
	if missingInfo == "" {
		return nil
	}
	have := map[string]bool{}
	for _, n := range already {
		have[strings.ToLower(n)] = true
	}
	lower := strings.ToLower(missingInfo)
	var extra []string
	for _, o := range s.objects {
		name := strings.ToLower(o.Name)
		bare := name
		if dot := strings.LastIndex(name, "."); dot >= 0 {
			bare = name[dot+1:]
		}
		if (strings.Contains(lower, name) || strings.Contains(lower, bare)) && !have[name] {
			extra = append(extra, o.Name)
			have[name] = true
		}
	}
	return extra
}

// ---------- tools mode ----------

func runToolsMode(ctx context.Context, deps *runtimeDeps, spec modelSpec, c reviewCase, s *objectStore) (string, int, int64, int64, error) {
	prompt := modeBasePrompt(c, s, true)
	if spec.Provider == providerAnthropic {
		return runToolsAnthropic(ctx, deps, spec, prompt, s)
	}
	return runToolsCompat(ctx, deps, spec, prompt, s)
}

func toolNames(raw string) ([]string, error) {
	var in struct {
		Names []string `json:"names"`
	}
	if err := json.Unmarshal([]byte(raw), &in); err != nil {
		return nil, err
	}
	return in.Names, nil
}

func runToolsAnthropic(ctx context.Context, deps *runtimeDeps, spec modelSpec, prompt string, s *objectStore) (string, int, int64, int64, error) {
	client := deps.anthropicClients[spec.Name]
	tool := anthropic.ToolParam{
		Name:        "get_objects",
		Description: anthropic.String("Fetch full definitions (DDL, statistics, classification) of named database objects. Lookup is kind-less: every object matching a name is returned; unknown names return 'not found'."),
		InputSchema: anthropic.ToolInputSchemaParam{
			Properties: map[string]any{
				"names": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
			},
		},
	}
	messages := []anthropic.MessageParam{
		anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
	}
	var inTok, outTok int64
	rounds := 0
	for range maxToolRounds {
		resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
			Model:     anthropic.Model(spec.ID),
			MaxTokens: maxOutputTokens,
			System:    []anthropic.TextBlockParam{{Text: systemPrompt + toolsExtraRule}},
			Messages:  messages,
			Tools:     []anthropic.ToolUnionParam{{OfTool: &tool}},
			OutputConfig: anthropic.OutputConfigParam{
				Effort: anthropic.OutputConfigEffort(deps.effort),
			},
		})
		rounds++
		if err != nil {
			return "", rounds, inTok, outTok, err
		}
		inTok += resp.Usage.InputTokens
		outTok += resp.Usage.OutputTokens
		if resp.StopReason == anthropic.StopReasonRefusal {
			return "", rounds, inTok, outTok, errors.New("refusal")
		}
		if resp.StopReason != anthropic.StopReasonToolUse {
			var text string
			for _, block := range resp.Content {
				if tb, ok := block.AsAny().(anthropic.TextBlock); ok {
					text += tb.Text
				}
			}
			return text, rounds, inTok, outTok, nil
		}
		messages = append(messages, resp.ToParam())
		var results []anthropic.ContentBlockParamUnion
		for _, block := range resp.Content {
			tu, ok := block.AsAny().(anthropic.ToolUseBlock)
			if !ok {
				continue
			}
			names, err := toolNames(tu.JSON.Input.Raw())
			content := ""
			if err != nil {
				content = "invalid input: " + err.Error()
			} else {
				content = s.lookup(names)
			}
			results = append(results, anthropic.NewToolResultBlock(tu.ID, content, err != nil))
		}
		messages = append(messages, anthropic.NewUserMessage(results...))
	}
	return "", rounds, inTok, outTok, errors.New("tool rounds exhausted without a verdict")
}

type compatToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func runToolsCompat(ctx context.Context, deps *runtimeDeps, spec modelSpec, prompt string, s *objectStore) (string, int, int64, int64, error) {
	tools := []map[string]any{{
		"type": "function",
		"function": map[string]any{
			"name":        "get_objects",
			"description": "Fetch full definitions (DDL, statistics, classification) of named database objects. Lookup is kind-less: every object matching a name is returned; unknown names return 'not found'.",
			"parameters": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"names": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
				},
				"required": []string{"names"},
			},
		},
	}}
	messages := []any{
		map[string]any{"role": "system", "content": systemPrompt + toolsExtraRule},
		map[string]any{"role": "user", "content": prompt},
	}
	var inTok, outTok int64
	rounds := 0
	for range maxToolRounds {
		body := map[string]any{
			"model":             spec.ID,
			"messages":          messages,
			"tools":             tools,
			spec.MaxTokensField: maxOutputTokens,
		}
		payload, err := json.Marshal(body)
		if err != nil {
			return "", rounds, inTok, outTok, err
		}
		status, respBody, err := postJSON(ctx, deps.httpc, spec, payload)
		rounds++
		if err != nil {
			return "", rounds, inTok, outTok, err
		}
		if status != 200 {
			return "", rounds, inTok, outTok, errors.Errorf("http %d: %.300s", status, respBody)
		}
		var cr struct {
			Choices []struct {
				Message json.RawMessage `json:"message"`
			} `json:"choices"`
			Usage struct {
				PromptTokens     int64 `json:"prompt_tokens"`
				CompletionTokens int64 `json:"completion_tokens"`
			} `json:"usage"`
		}
		if err := json.Unmarshal([]byte(respBody), &cr); err != nil {
			return "", rounds, inTok, outTok, errors.Wrapf(err, "decode: %.200s", respBody)
		}
		if len(cr.Choices) == 0 {
			return "", rounds, inTok, outTok, errors.Errorf("no choices: %.200s", respBody)
		}
		inTok += cr.Usage.PromptTokens
		outTok += cr.Usage.CompletionTokens
		var msg struct {
			Content   string           `json:"content"`
			ToolCalls []compatToolCall `json:"tool_calls"`
		}
		if err := json.Unmarshal(cr.Choices[0].Message, &msg); err != nil {
			return "", rounds, inTok, outTok, errors.Wrapf(err, "decode message: %.200s", respBody)
		}
		if len(msg.ToolCalls) == 0 {
			return msg.Content, rounds, inTok, outTok, nil
		}
		// Echo the assistant message verbatim: vendors embed extra fields
		// (e.g. Gemini's thought_signature) that must round-trip intact.
		messages = append(messages, cr.Choices[0].Message)
		for _, tc := range msg.ToolCalls {
			names, err := toolNames(tc.Function.Arguments)
			content := ""
			if err != nil {
				content = "invalid input: " + err.Error()
			} else {
				content = s.lookup(names)
			}
			messages = append(messages, map[string]any{
				"role": "tool", "tool_call_id": tc.ID, "content": content,
			})
		}
	}
	return "", rounds, inTok, outTok, errors.New("tool rounds exhausted without a verdict")
}

// callModel routes one plain (tool-less) call by provider.
func callModel(ctx context.Context, deps *runtimeDeps, spec modelSpec, system, prompt string) (string, int64, int64, error) {
	if spec.Provider == providerAnthropic {
		return callAnthropic(ctx, deps, spec, system, prompt, nil)
	}
	return callCompat(ctx, deps.httpc, spec, system, prompt)
}
