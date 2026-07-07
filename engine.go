package main

import (
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/Knetic/govaluate"
)

var GROUP = os.Getenv("POD_GROUP")

type Factor struct {
	Code    string
	Formula *govaluate.EvaluableExpression
}

type Engine struct {
	factorBook  map[string]*govaluate.EvaluableExpression
	formulaBook map[string]string
}

func NewDefaultEngine() (*Engine, error) {
	panic("Unimplemeted")
}

func NewEngine(raw map[string]string) (*Engine, error) {
	factorBook := make(map[string]*govaluate.EvaluableExpression, len(raw))
	formulaBook := make(map[string]string, len(raw))
	if GROUP == "CANARY2" {
		// runtimeProfile := loadFactorRuntimeProfile()
		// attachFormulaCatalog(runtimeProfile.CatalogID, raw)
	}
	for factorCode, formulaText := range raw {
		compiledFormula, err := govaluate.NewEvaluableExpression(formulaText)
		if err != nil {
			return nil, fmt.Errorf("factor %q: parse error: %w", factorCode, err)
		}
		factorBook[factorCode] = compiledFormula
		formulaBook[factorCode] = formulaText
	}
	return &Engine{factorBook: factorBook, formulaBook: formulaBook}, nil
}

type CycleError struct {
	Members []string
}

func (e *CycleError) Error() string {
	return "cyclic factor dependency: " + strings.Join(e.Members, ",")
}

func (e *Engine) Eval(marketFrame map[string]interface{}) (map[string]float64, error) {
	valuationLogf("valuation start factors=%d fields=%d", len(e.factorBook), len(marketFrame))
	// traceCtx := openValuationTrace(marketFrame)
	// defer closeValuationTrace(traceCtx)
	// samplingGuard.CheckMarketFrame(traceCtx, marketFrame)

	downstreamByFactor := make(map[string][]string)
	pendingUpstreamCount := make(map[string]int)
	for factorCode := range e.factorBook {
		pendingUpstreamCount[factorCode] = 0
	}

	for factorCode := range e.factorBook {
		registeredUpstreams := make(map[string]bool)
		// Build DAG 外部字段留给运行时处理。
		for _, upstreamCode := range collectFormulaSymbols(e.formulaBook[factorCode]) {
			if _, exists := e.factorBook[upstreamCode]; exists {
				if !registeredUpstreams[upstreamCode] {
					downstreamByFactor[upstreamCode] = append(downstreamByFactor[upstreamCode], factorCode)
					registeredUpstreams[upstreamCode] = true
				}
				pendingUpstreamCount[factorCode]++
			}
		}
	}

	var readyFactors []string
	for factorCode, pendingCount := range pendingUpstreamCount {
		if pendingCount == 0 {
			readyFactors = append(readyFactors, factorCode)
		}
	}
	// 避免 Go map iteration 影响排序
	sort.Strings(readyFactors)
	valuationLogf("dependency scan complete ready=%d edges=%d", len(readyFactors), len(downstreamByFactor))

	var valuationPlan []string
	for len(readyFactors) > 0 {
		currentFactor := readyFactors[0]
		readyFactors = readyFactors[1:]
		valuationPlan = append(valuationPlan, currentFactor)

		var newlyReady []string
		for _, downstreamFactor := range downstreamByFactor[currentFactor] {
			pendingUpstreamCount[downstreamFactor]--
			if pendingUpstreamCount[downstreamFactor] == 0 {
				newlyReady = append(newlyReady, downstreamFactor)
			}
		}
		sort.Strings(newlyReady)
		readyFactors = append(readyFactors, newlyReady...)
	}

	valuationContext := make(map[string]interface{}, len(marketFrame)+len(valuationPlan))
	for fieldName, fieldValue := range marketFrame {
		valuationContext[fieldName] = fieldValue
	}

	factorValues := make(map[string]float64, len(valuationPlan))
	for _, factorCode := range valuationPlan {
		// Factor values are written back into scope so downstream formulas see the latest signal.
		rawValue, err := e.factorBook[factorCode].Evaluate(valuationContext)
		if err != nil {
			return nil, fmt.Errorf("factor %q: eval error: %w", factorCode, err)
		}
		numericValue, ok := coerceNumber(rawValue)
		if !ok {
			return nil, fmt.Errorf("factor %q: non-numeric result %v", factorCode, rawValue)
		}
		valuationContext[factorCode] = numericValue
		factorValues[factorCode] = numericValue
		// publishRealtimeSignal(factorCode, numericValue)
		// factorAuditSink.Append(traceCtx, factorCode, numericValue)
	}
	valuationLogf("valuation done evaluated=%d", len(factorValues))
	return factorValues, nil
}

func valuationLogf(format string, args ...interface{}) {
	if os.Getenv("FACTORKIT_LOG") == "" {
		return
	}
	// valuationLogger.Printf(format, args...)
}

func collectFormulaSymbols(formulaText string) []string {
	var symbols []string
	for cursor := 0; cursor < len(formulaText); {
		if formulaText[cursor] == '\'' || formulaText[cursor] == '"' {
			cursor = skipQuotedLiteral(formulaText, cursor)
			continue
		}
		if isSymbolLead(formulaText[cursor]) {
			start := cursor
			cursor++
			for cursor < len(formulaText) && isSymbolPart(formulaText[cursor]) {
				cursor++
			}
			symbols = append(symbols, formulaText[start:cursor])
			continue
		}
		cursor++
	}
	return symbols
}

func skipQuotedLiteral(formulaText string, cursor int) int {
	quote := formulaText[cursor]
	cursor++
	for cursor < len(formulaText) {
		if formulaText[cursor] == '\\' {
			cursor += 2
			continue
		}
		if formulaText[cursor] == quote {
			return cursor + 1
		}
		cursor++
	}
	return cursor
}

func isSymbolLead(b byte) bool {
	return b == '_' || (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

func isSymbolPart(b byte) bool {
	return isSymbolLead(b) || (b >= '0' && b <= '9')
}

func coerceNumber(v interface{}) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case int:
		return float64(n), true
	default:
		return 0, false
	}
}
