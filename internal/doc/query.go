package doc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"

	"github.com/itchyny/gojq"

	"github.com/Equitable-Innovations/brevio/internal/xhtml"
)

// ErrBadJQ means the jq expression does not compile.
var ErrBadJQ = errors.New("invalid jq expression")

// ErrJQRuntime means the jq expression failed while it ran on the data.
var ErrJQRuntime = errors.New("jq runtime error")

// QueryXPath reads an XHTML file and runs an XPath expression on it.
func QueryXPath(path, expr string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	d, err := xhtml.Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidDocument, err)
	}
	return d.Query(expr)
}

// QueryJQ reads a JSON or JSONL file as a stream of JSON values and runs a jq
// expression on each value. It sets no environment loader and no input iterator,
// so the query gets no outside data.
func QueryJQ(path, expr string) ([]any, error) {
	code, err := compileJQ(expr)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var results []any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber() // keeps the digits of large integers until toJQValue converts them
	for {
		var value any
		if err := dec.Decode(&value); err == io.EOF {
			return results, nil
		} else if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidDocument, err)
		}
		values, err := runJQ(code, toJQValue(value))
		if err != nil {
			return nil, err
		}
		results = append(results, values...)
	}
}

func compileJQ(expr string) (*gojq.Code, error) {
	query, err := gojq.Parse(expr)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadJQ, err)
	}
	code, err := gojq.Compile(query)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrBadJQ, err)
	}
	return code, nil
}

func runJQ(code *gojq.Code, value any) ([]any, error) {
	var out []any
	iter := code.Run(value)
	for {
		result, ok := iter.Next()
		if !ok {
			return out, nil
		}
		if err, isErr := result.(error); isErr {
			return nil, fmt.Errorf("%w: %v", ErrJQRuntime, err)
		}
		out = append(out, finite(result))
	}
}

// toJQValue replaces each json.Number with a type that gojq accepts and that keeps the exact value of an integer.
func toJQValue(v any) any {
	switch x := v.(type) {
	case json.Number:
		return numberValue(x)
	case []any:
		for i, e := range x {
			x[i] = toJQValue(e)
		}
	case map[string]any:
		for k, e := range x {
			x[k] = toJQValue(e)
		}
	}
	return v
}

func numberValue(n json.Number) any {
	text := n.String()
	if i, err := strconv.ParseInt(text, 10, 64); err == nil {
		return int(i)
	}
	if !strings.ContainsAny(text, ".eE") {
		if b, ok := new(big.Int).SetString(text, 10); ok {
			return b
		}
	}
	f, _ := strconv.ParseFloat(text, 64) // a range error gives +-Inf, which finite handles
	return f
}

// finite replaces the numbers that JSON cannot hold, the way jq prints them: NaN becomes null and infinity
// becomes the largest float.
func finite(v any) any {
	switch x := v.(type) {
	case float64:
		switch {
		case math.IsNaN(x):
			return nil
		case math.IsInf(x, 1):
			return math.MaxFloat64
		case math.IsInf(x, -1):
			return -math.MaxFloat64
		}
	case []any:
		for i, e := range x {
			x[i] = finite(e)
		}
	case map[string]any:
		for k, e := range x {
			x[k] = finite(e)
		}
	}
	return v
}
