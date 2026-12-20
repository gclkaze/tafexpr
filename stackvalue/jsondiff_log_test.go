package stackvalue

import (
	"bytes"
	"strings"
	"testing"

	log "github.com/sirupsen/logrus"
)

func TestJSONDiffDebugLogCarriesNoValues(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	prev := log.GetLevel()
	log.SetLevel(log.DebugLevel)
	defer func() { log.SetOutput(log.StandardLogger().Out); log.SetLevel(prev) }()

	a := NewJSONStackValue(map[string]interface{}{"k": "SECRETVALUE-A"})
	b := NewJSONStackValue(map[string]interface{}{"k": "SECRETVALUE-B"})
	a.Equals(b)
	if strings.Contains(buf.String(), "SECRETVALUE") {
		t.Fatalf("log carries a value: %s", buf.String())
	}
}
