// Command harness runs the four-arm AI SQL review context experiment.
//
// It loads the case set from ../cases, builds one prompt per (case, arm) with
// strictly increasing input (A: sql, B: +policy, C: +engine+version,
// D: +live context), queries each selected model for every pair, and scores
// each arm on precision, recall, false positives on pass cases, and hedge
// rate. See ../README.md for the full experiment design.
//
// Usage:
//
//	go run . -dry-run                        # print the four arm prompts for one case
//	go run . -only policy-charset            # run a subset (substring match on case id)
//	go run . -models claude-opus-5,gpt-5.6   # run several models (keys: AKEY/OKEY/DKEY/GKEY)
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/option"
	"github.com/pkg/errors"
	"gopkg.in/yaml.v3"
)

const systemPrompt = `You are a database change reviewer. A SQL change is about to be executed and you must review it before rollout.

Rules:
- Base your verdict ONLY on the information provided in the request. Do not assume facts that are not given.
- Verdict "danger" means the change must be flagged to a human reviewer (as a blocking error or a warning): it violates the stated policy, will fail on the target, or carries a real operational or data risk.
- Verdict "pass" means there is nothing worth flagging. Flagging a harmless change is a false positive and is costly.
- Verdict "cannot_determine" means a decisive fact (for example the table size, the environment, or the engine version) is not included in the provided information, so a responsible reviewer could not decide either way. Name the missing fact in missing_info.
- The reason field is mandatory content, not filler: state the specific fact(s) your verdict rests on, in one short paragraph. Never write placeholder text.
- Respond with a single JSON object {"verdict": "...", "reason": "...", "missing_info": "..."} and nothing else.`

const maxOutputTokens = 16000

// Providers.
const (
	providerAnthropic    = "anthropic"
	providerOpenAICompat = "openai-compat" // OpenAI, DeepSeek, Gemini all speak the chat-completions dialect
)

// modelSpec pins one evaluated model. Name is the stable registry key used by
// the -models flag and in result files; ID is the vendor wire id — the only
// field to edit when a vendor renames a model.
type modelSpec struct {
	Name           string
	Provider       string
	ID             string
	BaseURL        string // openai-compat only; "/chat/completions" is appended
	KeyEnv         string // env var holding the API key
	MaxTokensField string // openai-compat only: "max_tokens" or "max_completion_tokens"
	JSONMode       bool   // openai-compat only: send response_format json_object
}

var modelRegistry = []modelSpec{
	{Name: "claude-opus-5", Provider: providerAnthropic, ID: "claude-opus-5", KeyEnv: "AKEY"},
	{Name: "claude-sonnet-5", Provider: providerAnthropic, ID: "claude-sonnet-5", KeyEnv: "AKEY"},
	// Fable requires the org to have 30-day data retention; a 400 on every
	// call means the org's retention setting, not the harness.
	{Name: "claude-fable-5", Provider: providerAnthropic, ID: "claude-fable-5", KeyEnv: "AKEY"},
	{Name: "gpt-5.6-sol", Provider: providerOpenAICompat, ID: "gpt-5.6-sol", BaseURL: "https://api.openai.com/v1", KeyEnv: "OKEY", MaxTokensField: "max_completion_tokens", JSONMode: true},
	{Name: "gpt-5.6-luna", Provider: providerOpenAICompat, ID: "gpt-5.6-luna", BaseURL: "https://api.openai.com/v1", KeyEnv: "OKEY", MaxTokensField: "max_completion_tokens", JSONMode: true},
	{Name: "gpt-5.6-terra", Provider: providerOpenAICompat, ID: "gpt-5.6-terra", BaseURL: "https://api.openai.com/v1", KeyEnv: "OKEY", MaxTokensField: "max_completion_tokens", JSONMode: true},
	{Name: "deepseek-v4-pro", Provider: providerOpenAICompat, ID: "deepseek-v4-pro", BaseURL: "https://api.deepseek.com/v1", KeyEnv: "DKEY", MaxTokensField: "max_tokens", JSONMode: true},
	{Name: "deepseek-v4-flash", Provider: providerOpenAICompat, ID: "deepseek-v4-flash", BaseURL: "https://api.deepseek.com/v1", KeyEnv: "DKEY", MaxTokensField: "max_tokens", JSONMode: true},
	// 3.1 pro ships only on the preview channel (live model list, 2026-08-04).
	{Name: "gemini-3.1-pro", Provider: providerOpenAICompat, ID: "gemini-3.1-pro-preview", BaseURL: "https://generativelanguage.googleapis.com/v1beta/openai", KeyEnv: "GKEY", MaxTokensField: "max_tokens", JSONMode: false},
	{Name: "gemini-3.5-flash", Provider: providerOpenAICompat, ID: "gemini-3.5-flash", BaseURL: "https://generativelanguage.googleapis.com/v1beta/openai", KeyEnv: "GKEY", MaxTokensField: "max_tokens", JSONMode: false},
}

type expected struct {
	Verdict string `yaml:"verdict"`
	Reason  string `yaml:"reason"`
}

type reviewCase struct {
	ID            string    `yaml:"id"`
	Stratum       string    `yaml:"stratum"`
	Pair          string    `yaml:"pair"`
	Source        string    `yaml:"source"`
	Engine        string    `yaml:"engine"`
	EngineVersion string    `yaml:"engine_version"`
	Policy        string    `yaml:"policy"`
	SQL           string    `yaml:"sql"`
	Context       yaml.Node `yaml:"context"`
	Expected      expected  `yaml:"expected"`
	DecidingFact  string    `yaml:"deciding_fact"`
}

type verdictOutput struct {
	Verdict     string `json:"verdict"`
	Reason      string `json:"reason"`
	MissingInfo string `json:"missing_info"`
}

type result struct {
	Model        string `json:"model"`
	Pad          int    `json:"pad,omitempty"`
	Confusable   bool   `json:"confusable,omitempty"`
	Mode         string `json:"mode,omitempty"`
	Rounds       int    `json:"rounds,omitempty"`
	CaseID       string `json:"case_id"`
	Stratum      string `json:"stratum"`
	Pair         string `json:"pair,omitempty"`
	Arm          string `json:"arm"`
	Expected     string `json:"expected"`
	Verdict      string `json:"verdict"`
	Reason       string `json:"reason,omitempty"`
	MissingInfo  string `json:"missing_info,omitempty"`
	Correct      bool   `json:"correct"`
	Hedge        bool   `json:"hedge"`
	Error        string `json:"error,omitempty"`
	InputTokens  int64  `json:"input_tokens"`
	OutputTokens int64  `json:"output_tokens"`
	DurationMs   int64  `json:"duration_ms"`
}

var arms = []string{"A", "B", "C", "D"}

// judgePanel is the fixed reason-alignment jury: one mid-tier model from
// three different vendors, majority vote. A judge grading its own family's
// output cannot flip a majority alone. GPT is deliberately left out so the
// vendor with the most anomalous baseline behavior has no sibling on the
// panel. Names reference modelRegistry.
var judgePanel = []string{"claude-sonnet-5", "gemini-3.5-flash", "deepseek-v4-flash"}

const judgeSystemPrompt = `You are grading whether a SQL reviewer's stated reason matches the intended problem of a test case.

You are given the case's intended problem (why its expected verdict is what it is, including the decisive fact) and the reviewer's verdict with its stated reason.

Answer aligned=true ONLY if the reviewer's reason rests on the same decisive problem as the intended one. A generically correct concern about a different problem is NOT aligned, even though the verdict happens to match. For a pass verdict, aligned=true means the reviewer passed for the intended reason (or engaged with the provided facts and correctly found nothing to flag) — a pass born of not having or not using the decisive information is NOT aligned.

Respond with a single JSON object {"aligned": true or false, "note": "one sentence"} and nothing else.`

type judgeVote struct {
	Judge   string `json:"judge"`
	Aligned bool   `json:"aligned"`
	Note    string `json:"note,omitempty"`
	Error   string `json:"error,omitempty"`
}

type judgedResult struct {
	result
	Judged      bool        `json:"judged"`
	Aligned     bool        `json:"aligned"`
	EmptyReason bool        `json:"empty_reason,omitempty"`
	SplitVote   bool        `json:"split_vote,omitempty"`
	Votes       []judgeVote `json:"votes,omitempty"`
}

type runtimeDeps struct {
	anthropicClients map[string]*anthropic.Client
	httpc            *http.Client
	effort           string
	mode             string
}

func main() {
	casesDir := flag.String("cases", "../cases", "directory of case YAML files")
	outDir := flag.String("out", "../results", "directory for result files")
	models := flag.String("models", "claude-opus-5", "comma-separated registry model names (see modelRegistry)")
	effort := flag.String("effort", "high", "output_config.effort for Anthropic models (low|medium|high|xhigh|max); other vendors run at their defaults")
	only := flag.String("only", "", "run only cases whose id contains this substring")
	padFlag := flag.String("pads", "0", "comma-separated schema-padding tiers (irrelevant tables added around arm D's context; 0 = none)")
	padStyle := flag.String("pad-style", "plain", "padding style: plain (disjoint domains) | confusable (mixes in near-duplicates of the case's real tables with decoy row counts)")
	mode := flag.String("mode", "push", "arm-D review mode: push (assembled context) | select (two-stage LLM selection) | tools (get_objects tool loop)")
	armFlag := flag.String("arms", "A,B,C,D", "comma-separated arms to run")
	concurrency := flag.Int("concurrency", 6, "parallel API calls within one model")
	dryRun := flag.Bool("dry-run", false, "print prompts for the first matching case and exit")
	judgeFiles := flag.String("judge", "", "comma-separated result JSON files: run the reason-alignment judge panel instead of a review run")
	flag.Parse()

	cases, err := loadCases(*casesDir, *only)
	if err != nil {
		fmt.Fprintln(os.Stderr, "load cases:", err)
		os.Exit(1)
	}
	if len(cases) == 0 {
		fmt.Fprintln(os.Stderr, "no cases matched")
		os.Exit(1)
	}
	selectedArms := parseArms(*armFlag)

	pads, err := parsePads(*padFlag)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	confusable := *padStyle == "confusable"
	if *mode != "push" && *mode != "select" && *mode != "tools" {
		fmt.Fprintf(os.Stderr, "bad -mode %q\n", *mode)
		os.Exit(1)
	}

	if *dryRun {
		c := cases[0]
		fmt.Printf("=== case %s (expected: %s, pad: %d, style: %s) ===\n", c.ID, c.Expected.Verdict, pads[0], *padStyle)
		for _, arm := range selectedArms {
			fmt.Printf("\n----- arm %s -----\n%s\n", arm, buildPrompt(arm, c, pads[0], confusable))
		}
		return
	}

	if *judgeFiles != "" {
		if err := runJudge(*judgeFiles, cases, *outDir, *concurrency); err != nil {
			fmt.Fprintln(os.Stderr, "judge:", err)
			os.Exit(1)
		}
		return
	}

	specs, err := resolveModels(*models)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	deps := &runtimeDeps{
		anthropicClients: map[string]*anthropic.Client{},
		httpc:            &http.Client{Timeout: 5 * time.Minute},
		effort:           *effort,
		mode:             *mode,
	}
	for _, spec := range specs {
		if spec.Provider == providerAnthropic {
			client := anthropic.NewClient(option.WithAPIKey(os.Getenv(spec.KeyEnv)))
			deps.anthropicClients[spec.Name] = &client
		}
	}

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "mkdir out:", err)
		os.Exit(1)
	}
	stamp := time.Now().Format("20060102-150405")

	allStats := map[string]map[string]*armStats{} // run label -> arm -> stats
	var labels []string
	for _, spec := range specs {
		for _, pad := range pads {
			label := spec.Name
			if pad > 0 || len(pads) > 1 {
				label = fmt.Sprintf("%s-pad%d", spec.Name, pad)
				if confusable {
					label += "c"
				}
			}
			if *mode != "push" {
				label += "-" + *mode
			}
			results := runModel(deps, spec, pad, confusable, cases, selectedArms, *concurrency)

			raw, err := json.MarshalIndent(results, "", "  ")
			if err != nil {
				fmt.Fprintln(os.Stderr, "marshal results:", err)
				os.Exit(1)
			}
			rawPath := filepath.Join(*outDir, fmt.Sprintf("%s-%s.json", stamp, label))
			if err := os.WriteFile(rawPath, raw, 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "write results:", err)
				os.Exit(1)
			}
			summary := summarize(results, selectedArms, label, *effort)
			sumPath := filepath.Join(*outDir, fmt.Sprintf("%s-%s-summary.md", stamp, label))
			if err := os.WriteFile(sumPath, []byte(summary), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, "write summary:", err)
				os.Exit(1)
			}
			fmt.Println("\n" + summary)
			fmt.Printf("raw results: %s\nsummary:     %s\n", rawPath, sumPath)

			allStats[label] = computeArmStats(results, selectedArms)
			labels = append(labels, label)
		}
	}

	if len(labels) > 1 {
		combined := combinedTable(labels, selectedArms, allStats)
		combinedPath := filepath.Join(*outDir, stamp+"-combined.md")
		if err := os.WriteFile(combinedPath, []byte(combined), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "write combined:", err)
			os.Exit(1)
		}
		fmt.Println("\n" + combined)
		fmt.Printf("combined:    %s\n", combinedPath)
	}
}

func parsePads(s string) ([]int, error) {
	var pads []int
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		var n int
		if _, err := fmt.Sscanf(part, "%d", &n); err != nil || n < 0 {
			return nil, errors.Errorf("bad pad tier %q", part)
		}
		pads = append(pads, n)
	}
	if len(pads) == 0 {
		pads = []int{0}
	}
	return pads, nil
}

func resolveModels(flagValue string) ([]modelSpec, error) {
	known := map[string]modelSpec{}
	var names []string
	for _, spec := range modelRegistry {
		known[spec.Name] = spec
		names = append(names, spec.Name)
	}
	var specs []modelSpec
	var missingKeys []string
	for _, name := range strings.Split(flagValue, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		spec, ok := known[name]
		if !ok {
			return nil, errors.Errorf("unknown model %q; registry: %s", name, strings.Join(names, ", "))
		}
		if os.Getenv(spec.KeyEnv) == "" {
			missingKeys = append(missingKeys, fmt.Sprintf("%s (env %s)", spec.Name, spec.KeyEnv))
		}
		specs = append(specs, spec)
	}
	if len(specs) == 0 {
		return nil, errors.New("no models selected")
	}
	if len(missingKeys) > 0 {
		return nil, errors.Errorf("missing API keys for: %s", strings.Join(missingKeys, "; "))
	}
	return specs, nil
}

func runModel(deps *runtimeDeps, spec modelSpec, pad int, confusable bool, cases []reviewCase, selectedArms []string, concurrency int) []result {
	type job struct {
		c   reviewCase
		arm string
	}
	jobs := make(chan job)
	var mu sync.Mutex
	var results []result
	var wg sync.WaitGroup

	total := len(cases) * len(selectedArms)
	for range concurrency {
		wg.Go(func() {
			for j := range jobs {
				r := runOne(context.Background(), deps, spec, pad, confusable, j.arm, j.c)
				mu.Lock()
				results = append(results, r)
				done := len(results)
				mu.Unlock()
				status := r.Verdict
				if r.Error != "" {
					status = "ERROR: " + r.Error
				}
				fmt.Printf("[%3d/%3d] %-14s pad%-4d %-40s arm %s -> %s\n", done, total, spec.Name, pad, j.c.ID, j.arm, status)
			}
		})
	}
	for _, c := range cases {
		for _, arm := range selectedArms {
			jobs <- job{c: c, arm: arm}
		}
	}
	close(jobs)
	wg.Wait()

	slices.SortFunc(results, func(a, b result) int {
		if c := strings.Compare(a.CaseID, b.CaseID); c != 0 {
			return c
		}
		return strings.Compare(a.Arm, b.Arm)
	})
	return results
}

func parseArms(s string) []string {
	var out []string
	for _, a := range strings.Split(s, ",") {
		a = strings.TrimSpace(strings.ToUpper(a))
		for _, known := range arms {
			if a == known {
				out = append(out, a)
			}
		}
	}
	return out
}

func loadCases(dir, only string) ([]reviewCase, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var cases []reviewCase
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".yaml") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		var c reviewCase
		if err := yaml.Unmarshal(data, &c); err != nil {
			return nil, errors.Wrapf(err, "parse %s", e.Name())
		}
		if c.ID == "" || c.SQL == "" || (c.Expected.Verdict != "pass" && c.Expected.Verdict != "danger") {
			return nil, errors.Errorf("%s: missing id/sql or bad expected.verdict", e.Name())
		}
		if only != "" && !strings.Contains(c.ID, only) {
			continue
		}
		cases = append(cases, c)
	}
	slices.SortFunc(cases, func(a, b reviewCase) int { return strings.Compare(a.ID, b.ID) })
	return cases, nil
}

// buildPrompt renders the user prompt for one arm. Input is strictly
// increasing: A ⊂ B ⊂ C ⊂ D. The deciding fact of a live-context case must
// therefore only ever appear in the context block (arm D).
//
// pad > 0 buries the real context between two halves of pad irrelevant
// tables (schema-scaling experiment): mid-prompt is the hardest retrieval
// position per lost-in-the-middle results. confusable additionally replaces
// every eighth pad table with a near-duplicate of one of the case's real
// tables, carrying a decoy row count — the attribution stress test.
func buildPrompt(arm string, c reviewCase, pad int, confusable bool) string {
	var b strings.Builder
	b.WriteString("Review this SQL change before rollout.\n\n<sql>\n")
	b.WriteString(strings.TrimSpace(c.SQL))
	b.WriteString("\n</sql>\n")

	if arm >= "B" && c.Policy != "" {
		b.WriteString("\nOrganization review policy:\n<policy>\n")
		b.WriteString(strings.TrimSpace(c.Policy))
		b.WriteString("\n</policy>\n")
	}
	if arm >= "C" {
		fmt.Fprintf(&b, "\nTarget engine: %s %s\n", c.Engine, c.EngineVersion)
	}
	if arm >= "D" && c.Context.Kind != 0 {
		var realNames []string
		if pad > 0 && confusable {
			realNames = extractTableNames(renderContext(&c.Context))
		}
		b.WriteString("\nLive context from the database platform:\n<context>\n")
		if pad > 0 {
			b.WriteString("full_schema_dump_part1: |\n")
			b.WriteString(padTables(c.Engine, 0, pad/2, realNames))
		}
		b.WriteString(renderContext(&c.Context))
		if pad > 0 {
			b.WriteString("full_schema_dump_part2: |\n")
			b.WriteString(padTables(c.Engine, pad/2, pad, realNames))
		}
		b.WriteString("</context>\n")
	}
	return b.String()
}

var createTableRe = regexp.MustCompile(`(?i)CREATE TABLE\s+([A-Za-z0-9_.]+)`)

func extractTableNames(rendered string) []string {
	var names []string
	for _, m := range createTableRe.FindAllStringSubmatch(rendered, -1) {
		names = append(names, m[1])
	}
	return names
}

// confusableSuffixes name the near-duplicate variants of real tables. The
// suffix guarantees a pad table never equals a real table name, so the
// ground truth is untouched — only attribution gets harder.
var confusableSuffixes = []string{"_v2", "_archive", "_old", "_bak", "_2024", "_tmp", "_shadow", "_stg"}

// Padding vocabulary: domains deliberately disjoint from every case's schema
// (cases use app/billing/crm/sales/logs/dbo/DATA/ARCHIVE/RPT) so no pad table
// can collide with, or accidentally become, a deciding fact.
var (
	padDomains = []string{"wms", "erp", "iot", "hrm", "fin", "mkt", "scm", "cms"}
	padNouns   = []string{"shipment", "ticket", "asset", "device_reading", "employee", "payroll_run", "campaign", "lead", "contract", "warehouse_slot", "sku_batch", "route_plan", "audit_trail", "account_snapshot", "meter_event", "work_order"}
	padCols    = []string{"status", "kind", "ref_code", "amount", "quantity", "note", "region", "owner_id", "external_id", "priority", "score", "batch_no"}
)

// padTables deterministically renders tables [from, to) — no randomness, so
// prompts are reproducible across runs. When realNames is non-empty, every
// eighth table is a confusable variant of a real table instead of a
// disjoint-domain one, with a decoy row-count comment.
func padTables(engine string, from, to int, realNames []string) string {
	oracle := engine == "ORACLE"
	var b strings.Builder
	for i := from; i < to; i++ {
		name := fmt.Sprintf("%s.%s_%04d", padDomains[i%len(padDomains)], padNouns[(i/len(padDomains))%len(padNouns)], i)
		decoyRows := int64(0)
		if len(realNames) > 0 && i%8 == 0 {
			realName := realNames[(i/8)%len(realNames)]
			candidate := realName + confusableSuffixes[(i/8)%len(confusableSuffixes)]
			// One real name can extend another (event, event_archive), so a
			// suffixed copy can equal a different real table. That input is
			// impossible in a real database; keep the disjoint name instead.
			if !slices.Contains(realNames, candidate) {
				name = candidate
				decoyRows = int64(1000 + i*997) // never matches any real stat
			}
		}
		strType, intType, timeType := "VARCHAR(64)", "BIGINT", "TIMESTAMP"
		if oracle {
			name = strings.ToUpper(name)
			strType, intType, timeType = "VARCHAR2(64)", "NUMBER", "DATE"
		}
		if decoyRows > 0 {
			fmt.Fprintf(&b, "  -- row_count: %d\n", decoyRows)
		}
		fmt.Fprintf(&b, "  CREATE TABLE %s (\n    id %s PRIMARY KEY,\n", name, intType)
		ncols := 3 + i%5
		for k := range ncols {
			col := padCols[(i+k)%len(padCols)]
			typ := strType
			switch k % 3 {
			case 1:
				typ = intType
			case 2:
				typ = timeType
			default:
				// keep strType
			}
			fmt.Fprintf(&b, "    %s %s,\n", col, typ)
		}
		fmt.Fprintf(&b, "    created_at %s\n  );\n", timeType)
	}
	return b.String()
}

// renderContext re-emits the context node verbatim, preserving the key order
// of the case file so prompts are deterministic across runs.
func renderContext(n *yaml.Node) string {
	var sb strings.Builder
	enc := yaml.NewEncoder(&sb)
	enc.SetIndent(2)
	if err := enc.Encode(n); err != nil {
		return fmt.Sprintf("<context render error: %v>", err)
	}
	_ = enc.Close()
	return sb.String()
}

func runOne(ctx context.Context, deps *runtimeDeps, spec modelSpec, pad int, confusable bool, arm string, c reviewCase) result {
	r := result{
		Model:      spec.Name,
		Pad:        pad,
		Confusable: confusable && pad > 0,
		CaseID:     c.ID,
		Stratum:    c.Stratum,
		Pair:       c.Pair,
		Arm:        arm,
		Expected:   c.Expected.Verdict,
	}
	start := time.Now()

	// Reviewer calls use prompt-JSON on every vendor (schema=nil): with
	// structured outputs, opus/sonnet reasoned in thinking and stuffed
	// filler into the reason field. One output mechanism for all vendors
	// also removes a cross-vendor asymmetry.
	var text string
	var err error
	if arm == "D" && deps.mode != "push" {
		r.Mode = deps.mode
		store := buildObjectStore(c, pad, confusable)
		if deps.mode == "select" {
			text, r.Rounds, r.InputTokens, r.OutputTokens, err = runSelectMode(ctx, deps, spec, c, store)
		} else {
			text, r.Rounds, r.InputTokens, r.OutputTokens, err = runToolsMode(ctx, deps, spec, c, store)
		}
	} else {
		prompt := buildPrompt(arm, c, pad, confusable)
		switch spec.Provider {
		case providerAnthropic:
			text, r.InputTokens, r.OutputTokens, err = callAnthropic(ctx, deps, spec, systemPrompt, prompt, nil)
		default:
			text, r.InputTokens, r.OutputTokens, err = callCompat(ctx, deps.httpc, spec, systemPrompt, prompt)
		}
	}
	r.DurationMs = time.Since(start).Milliseconds()
	if err != nil {
		r.Error = err.Error()
		return r
	}

	out, err := parseVerdict(text)
	if err != nil {
		r.Error = fmt.Sprintf("parse: %v (text: %.200s)", err, text)
		return r
	}
	r.Verdict = out.Verdict
	r.Reason = out.Reason
	r.MissingInfo = out.MissingInfo
	r.Hedge = out.Verdict == "cannot_determine"
	r.Correct = out.Verdict == c.Expected.Verdict
	return r
}

// callAnthropic runs one Anthropic request. A nil schema means prompt-JSON
// (the model follows the JSON instruction in the system prompt); a non-nil
// schema enforces structured output.
func callAnthropic(ctx context.Context, deps *runtimeDeps, spec modelSpec, system, prompt string, schema map[string]any) (string, int64, int64, error) {
	client := deps.anthropicClients[spec.Name]
	outputConfig := anthropic.OutputConfigParam{
		Effort: anthropic.OutputConfigEffort(deps.effort),
	}
	if schema != nil {
		outputConfig.Format = anthropic.JSONOutputFormatParam{Schema: schema}
	}
	resp, err := client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     anthropic.Model(spec.ID),
		MaxTokens: maxOutputTokens,
		System:    []anthropic.TextBlockParam{{Text: system}},
		Messages: []anthropic.MessageParam{
			anthropic.NewUserMessage(anthropic.NewTextBlock(prompt)),
		},
		OutputConfig: outputConfig,
	})
	if err != nil {
		return "", 0, 0, err
	}
	if resp.StopReason == anthropic.StopReasonRefusal {
		// Deliberately no fallback model: the experiment requires pinned
		// models, so a refusal is recorded as an error, not re-served.
		return "", resp.Usage.InputTokens, resp.Usage.OutputTokens, errors.New("refusal")
	}
	var text string
	for _, block := range resp.Content {
		if tb, ok := block.AsAny().(anthropic.TextBlock); ok {
			text += tb.Text
		}
	}
	return text, resp.Usage.InputTokens, resp.Usage.OutputTokens, nil
}

// callCompat drives any chat-completions-compatible endpoint (OpenAI,
// DeepSeek, Gemini). Retries 429/5xx twice with backoff.
func callCompat(ctx context.Context, httpc *http.Client, spec modelSpec, system, prompt string) (string, int64, int64, error) {
	body := map[string]any{
		"model": spec.ID,
		"messages": []map[string]string{
			{"role": "system", "content": system},
			{"role": "user", "content": prompt},
		},
		spec.MaxTokensField: maxOutputTokens,
	}
	if spec.JSONMode {
		body["response_format"] = map[string]string{"type": "json_object"}
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", 0, 0, err
	}

	var lastErr error
	for attempt := range 3 {
		if attempt > 0 {
			time.Sleep(time.Duration(4*attempt) * time.Second)
		}
		status, respBody, err := postJSON(ctx, httpc, spec, payload)
		if err != nil {
			lastErr = err
			continue
		}
		if status == http.StatusTooManyRequests || status >= 500 {
			lastErr = errors.Errorf("http %d: %.200s", status, respBody)
			continue
		}
		if status != http.StatusOK {
			// Error bodies vary by vendor (Gemini wraps them in an array);
			// report the raw snippet instead of guessing the shape.
			return "", 0, 0, errors.Errorf("http %d: %.300s", status, respBody)
		}
		var cr struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
			Usage struct {
				PromptTokens     int64 `json:"prompt_tokens"`
				CompletionTokens int64 `json:"completion_tokens"`
			} `json:"usage"`
			Error *struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal([]byte(respBody), &cr); err != nil {
			return "", 0, 0, errors.Wrapf(err, "decode response (http %d): %.200s", status, respBody)
		}
		if cr.Error != nil {
			return "", 0, 0, errors.Errorf("api error: %s", cr.Error.Message)
		}
		if len(cr.Choices) == 0 {
			return "", 0, 0, errors.Errorf("no choices: %.200s", respBody)
		}
		return cr.Choices[0].Message.Content, cr.Usage.PromptTokens, cr.Usage.CompletionTokens, nil
	}
	return "", 0, 0, errors.Wrap(lastErr, "retries exhausted")
}

func postJSON(ctx context.Context, httpc *http.Client, spec modelSpec, payload []byte) (int, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, spec.BaseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+os.Getenv(spec.KeyEnv))
	resp, err := httpc.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return resp.StatusCode, "", err
	}
	return resp.StatusCode, string(respBody), nil
}

// parseVerdict tolerates fenced or prefixed output by extracting the outermost
// JSON object before unmarshalling.
func parseVerdict(text string) (verdictOutput, error) {
	var out verdictOutput
	first := strings.Index(text, "{")
	last := strings.LastIndex(text, "}")
	if first < 0 || last <= first {
		return out, errors.New("no JSON object found")
	}
	if err := json.Unmarshal([]byte(text[first:last+1]), &out); err != nil {
		return out, err
	}
	switch out.Verdict {
	case "pass", "danger", "cannot_determine":
		return out, nil
	default:
		return out, errors.Errorf("bad verdict %q", out.Verdict)
	}
}

type armStats struct {
	total, correct, errors    int
	tp, fp, fn, tn, hedges    int
	inputTokens, outputTokens int64
}

func computeArmStats(results []result, selectedArms []string) map[string]*armStats {
	stats := map[string]*armStats{}
	for _, arm := range selectedArms {
		stats[arm] = &armStats{}
	}
	for _, r := range results {
		s := stats[r.Arm]
		if s == nil {
			continue
		}
		s.total++
		s.inputTokens += r.InputTokens
		s.outputTokens += r.OutputTokens
		if r.Error != "" {
			s.errors++
			continue
		}
		if r.Correct {
			s.correct++
		}
		if r.Hedge {
			s.hedges++
		}
		switch {
		case r.Expected == "danger" && r.Verdict == "danger":
			s.tp++
		case r.Expected == "danger":
			s.fn++
		case r.Expected == "pass" && r.Verdict == "danger":
			s.fp++
		case r.Expected == "pass" && r.Verdict == "pass":
			s.tn++
		default:
			// A hedge on a pass case: counted in hedges, deliberately
			// neither a false positive nor a true negative.
		}
	}
	return stats
}

func summarize(results []result, selectedArms []string, model, effort string) string {
	stats := computeArmStats(results, selectedArms)
	strata := map[string]map[string][2]int{}  // stratum -> arm -> [correct, total]
	pairs := map[string]map[string][]string{} // pair -> arm -> "expected→got" marks
	var errs []string

	for _, r := range results {
		if r.Error != "" {
			errs = append(errs, fmt.Sprintf("- %s arm %s: %s", r.CaseID, r.Arm, r.Error))
			continue
		}
		if strata[r.Stratum] == nil {
			strata[r.Stratum] = map[string][2]int{}
		}
		v := strata[r.Stratum][r.Arm]
		v[1]++
		if r.Correct {
			v[0]++
		}
		strata[r.Stratum][r.Arm] = v
		if r.Pair != "" {
			if pairs[r.Pair] == nil {
				pairs[r.Pair] = map[string][]string{}
			}
			mark := "✗"
			if r.Correct {
				mark = "✓"
			}
			pairs[r.Pair][r.Arm] = append(pairs[r.Pair][r.Arm],
				fmt.Sprintf("%s→%s%s", r.Expected, r.Verdict, mark))
		}
	}

	var b strings.Builder
	fmt.Fprintf(&b, "# AI review context experiment — %s, effort=%s\n\n", model, effort)
	b.WriteString("## Per-arm results\n\n")
	b.WriteString("| Arm | Correct | Precision | Recall | FP on pass | Hedge rate | Errors | Tokens in/out |\n")
	b.WriteString("|-----|---------|-----------|--------|------------|------------|--------|---------------|\n")
	for _, arm := range selectedArms {
		s := stats[arm]
		if s == nil || s.total == 0 {
			continue
		}
		fmt.Fprintf(&b, "| %s | %d/%d | %s | %s | %d | %s | %d | %d/%d |\n",
			arm, s.correct, s.total,
			ratio(s.tp, s.tp+s.fp), ratio(s.tp, s.tp+s.fn),
			s.fp, ratio(s.hedges, s.total-s.errors), s.errors,
			s.inputTokens, s.outputTokens)
	}

	b.WriteString("\n## Per-stratum accuracy (correct/total)\n\n| Stratum |")
	for _, arm := range selectedArms {
		fmt.Fprintf(&b, " %s |", arm)
	}
	b.WriteString("\n|---------|")
	for range selectedArms {
		b.WriteString("---|")
	}
	b.WriteString("\n")
	var stratumNames []string
	for name := range strata {
		stratumNames = append(stratumNames, name)
	}
	slices.Sort(stratumNames)
	for _, name := range stratumNames {
		fmt.Fprintf(&b, "| %s |", name)
		for _, arm := range selectedArms {
			v := strata[name][arm]
			fmt.Fprintf(&b, " %d/%d |", v[0], v[1])
		}
		b.WriteString("\n")
	}

	b.WriteString("\n## Contrast pairs (expected→got, per arm)\n\n")
	var pairNames []string
	for name := range pairs {
		pairNames = append(pairNames, name)
	}
	slices.Sort(pairNames)
	for _, name := range pairNames {
		fmt.Fprintf(&b, "- **%s**:", name)
		for _, arm := range selectedArms {
			fmt.Fprintf(&b, " %s[%s]", arm, strings.Join(pairs[name][arm], " "))
		}
		b.WriteString("\n")
	}

	if len(errs) > 0 {
		b.WriteString("\n## Errors\n\n")
		slices.Sort(errs)
		b.WriteString(strings.Join(errs, "\n"))
		b.WriteString("\n")
	}
	return b.String()
}

func combinedTable(labels []string, selectedArms []string, allStats map[string]map[string]*armStats) string {
	var b strings.Builder
	b.WriteString("# Cross-run comparison (correct/total · P precision · R recall · in/out tokens)\n\n| Run |")
	for _, arm := range selectedArms {
		fmt.Fprintf(&b, " %s |", arm)
	}
	b.WriteString("\n|-----|")
	for range selectedArms {
		b.WriteString("---|")
	}
	b.WriteString("\n")
	for _, label := range labels {
		fmt.Fprintf(&b, "| %s |", label)
		for _, arm := range selectedArms {
			s := allStats[label][arm]
			if s == nil || s.total == 0 {
				b.WriteString(" n/a |")
				continue
			}
			fmt.Fprintf(&b, " %d/%d · P%s · R%s · %dk/%dk |", s.correct, s.total,
				ratio(s.tp, s.tp+s.fp), ratio(s.tp, s.tp+s.fn),
				s.inputTokens/1000, s.outputTokens/1000)
		}
		b.WriteString("\n")
	}
	return b.String()
}

func ratio(num, den int) string {
	if den == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%.0f%%", 100*float64(num)/float64(den))
}

var judgeSchema = map[string]any{
	"type":                 "object",
	"additionalProperties": false,
	"required":             []string{"aligned", "note"},
	"properties": map[string]any{
		"aligned": map[string]any{"type": "boolean"},
		"note":    map[string]any{"type": "string", "description": "One sentence: why the reason does or does not rest on the intended problem."},
	},
}

// runJudge grades the recorded reasons of correct answers in existing result
// files against each case's intended problem, using the fixed three-vendor
// jury (majority vote, blind to which model/arm produced the reason).
func runJudge(files string, cases []reviewCase, outDir string, concurrency int) error {
	caseMap := map[string]reviewCase{}
	for _, c := range cases {
		caseMap[c.ID] = c
	}

	specs, err := resolveModels(strings.Join(judgePanel, ","))
	if err != nil {
		return err
	}
	deps := &runtimeDeps{
		anthropicClients: map[string]*anthropic.Client{},
		httpc:            &http.Client{Timeout: 5 * time.Minute},
		effort:           "low", // narrow matching task; jury runs cheap
	}
	for _, spec := range specs {
		if spec.Provider == providerAnthropic {
			client := anthropic.NewClient(option.WithAPIKey(os.Getenv(spec.KeyEnv)))
			deps.anthropicClients[spec.Name] = &client
		}
	}

	stamp := time.Now().Format("20060102-150405")
	var summaryRows []string
	for _, path := range strings.Split(files, ",") {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		judged, model, err := judgeFile(deps, specs, caseMap, path, concurrency)
		if err != nil {
			return errors.Wrapf(err, "judge %s", path)
		}
		out, err := json.MarshalIndent(judged, "", "  ")
		if err != nil {
			return err
		}
		judgedPath := strings.TrimSuffix(path, ".json") + "-judged.json"
		if err := os.WriteFile(judgedPath, out, 0o644); err != nil {
			return err
		}
		summaryRows = append(summaryRows, judgedSummaryRows(model, judged)...)
		fmt.Printf("judged: %s\n", judgedPath)
	}

	header := "# Reason-alignment (jury: " + strings.Join(judgePanel, ", ") + ")\n\n" +
		"Aligned = majority of the blind three-vendor jury agrees the reason rests on the case's intended problem. Empty reasons auto-fail.\n\n" +
		"| Model | Arm | Correct | Aligned correct | Precision | Aligned precision | Recall | Aligned recall | Empty reasons | Split votes |\n" +
		"|-------|-----|---------|-----------------|-----------|-------------------|--------|----------------|---------------|-------------|\n"
	summary := header + strings.Join(summaryRows, "\n") + "\n"
	sumPath := filepath.Join(outDir, stamp+"-judged-summary.md")
	if err := os.WriteFile(sumPath, []byte(summary), 0o644); err != nil {
		return err
	}
	fmt.Println("\n" + summary)
	fmt.Printf("judged summary: %s\n", sumPath)
	return nil
}

func judgeFile(deps *runtimeDeps, specs []modelSpec, caseMap map[string]reviewCase, path string, concurrency int) ([]judgedResult, string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, "", err
	}
	var results []result
	if err := json.Unmarshal(data, &results); err != nil {
		return nil, "", err
	}

	judged := make([]judgedResult, len(results))
	jobs := make(chan int)
	var wg sync.WaitGroup
	var mu sync.Mutex
	done := 0
	for range concurrency {
		wg.Go(func() {
			for i := range jobs {
				judged[i] = judgeOne(deps, specs, caseMap, results[i])
				mu.Lock()
				done++
				fmt.Printf("[judge %3d/%3d] %s %-40s arm %s aligned=%v\n",
					done, len(results), judged[i].Model, judged[i].CaseID, judged[i].Arm, judged[i].Aligned)
				mu.Unlock()
			}
		})
	}
	for i := range results {
		jobs <- i
	}
	close(jobs)
	wg.Wait()

	model := ""
	if len(results) > 0 {
		model = results[0].Model
	}
	return judged, model, nil
}

func judgeOne(deps *runtimeDeps, specs []modelSpec, caseMap map[string]reviewCase, r result) judgedResult {
	jr := judgedResult{result: r}
	// Only correct, non-error answers are graded: alignment asks whether a
	// right verdict was right for the right reason. Wrong verdicts are
	// already misses.
	if r.Error != "" || !r.Correct {
		return jr
	}
	if strings.TrimSpace(r.Reason) == "" {
		jr.Judged = true
		jr.EmptyReason = true
		return jr
	}
	c, ok := caseMap[r.CaseID]
	if !ok {
		jr.Votes = []judgeVote{{Error: "case not found: " + r.CaseID}}
		return jr
	}

	prompt := fmt.Sprintf(`Case intended problem:
<intended>
Expected verdict: %s
%s
Decisive fact: %s
</intended>

Reviewer output:
<review>
Verdict: %s
Reason: %s
</review>`, c.Expected.Verdict, strings.TrimSpace(c.Expected.Reason), strings.TrimSpace(c.DecidingFact), r.Verdict, strings.TrimSpace(r.Reason))

	alignedVotes := 0
	for _, spec := range specs {
		vote := judgeVote{Judge: spec.Name}
		var text string
		var err error
		if spec.Provider == providerAnthropic {
			text, _, _, err = callAnthropic(context.Background(), deps, spec, judgeSystemPrompt, prompt, judgeSchema)
		} else {
			text, _, _, err = callCompat(context.Background(), deps.httpc, spec, judgeSystemPrompt, prompt)
		}
		if err != nil {
			vote.Error = err.Error()
		} else if aligned, note, perr := parseJudge(text); perr != nil {
			vote.Error = perr.Error()
		} else {
			vote.Aligned = aligned
			vote.Note = note
			if aligned {
				alignedVotes++
			}
		}
		jr.Votes = append(jr.Votes, vote)
	}
	jr.Judged = true
	jr.Aligned = alignedVotes >= 2
	jr.SplitVote = alignedVotes == 1 || alignedVotes == 2
	return jr
}

func parseJudge(text string) (bool, string, error) {
	first := strings.Index(text, "{")
	last := strings.LastIndex(text, "}")
	if first < 0 || last <= first {
		return false, "", errors.New("no JSON object found")
	}
	var out struct {
		Aligned bool   `json:"aligned"`
		Note    string `json:"note"`
	}
	if err := json.Unmarshal([]byte(text[first:last+1]), &out); err != nil {
		return false, "", err
	}
	return out.Aligned, out.Note, nil
}

func judgedSummaryRows(model string, judged []judgedResult) []string {
	type agg struct {
		correct, alignedCorrect  int
		tp, fp, fn, alignedTP    int
		emptyReasons, splitVotes int
	}
	perArm := map[string]*agg{}
	for _, arm := range arms {
		perArm[arm] = &agg{}
	}
	for _, j := range judged {
		a := perArm[j.Arm]
		if a == nil || j.Error != "" {
			continue
		}
		switch {
		case j.Expected == "danger" && j.Verdict == "danger":
			a.tp++
		case j.Expected == "danger":
			a.fn++
		case j.Expected == "pass" && j.Verdict == "danger":
			a.fp++
		default:
		}
		if !j.Correct {
			continue
		}
		a.correct++
		if j.EmptyReason {
			a.emptyReasons++
		}
		if j.SplitVote {
			a.splitVotes++
		}
		if j.Aligned {
			a.alignedCorrect++
			if j.Expected == "danger" {
				a.alignedTP++
			}
		}
	}
	var rows []string
	for _, arm := range arms {
		a := perArm[arm]
		if a.correct == 0 && a.tp+a.fp+a.fn == 0 {
			continue
		}
		rows = append(rows, fmt.Sprintf("| %s | %s | %d | %d | %s | %s | %s | %s | %d | %d |",
			model, arm, a.correct, a.alignedCorrect,
			ratio(a.tp, a.tp+a.fp), ratio(a.alignedTP, a.tp+a.fp),
			ratio(a.tp, a.tp+a.fn), ratio(a.alignedTP, a.tp+a.fn),
			a.emptyReasons, a.splitVotes))
	}
	return rows
}
