package statsd

import (
	"fmt"
	"testing"
)

func TestAggregatorFlushManySets(t *testing.T) {
	a := newAggregator(nil, 0, 8)
	const contexts, values = 129, 17
	for cycle := 0; cycle < 3; cycle++ {
		for i := 0; i < contexts; i++ {
			name := fmt.Sprintf("set.%d", i)
			tags := []string{fmt.Sprintf("instance:%d", i)}
			for j := 0; j < values; j++ {
				value := fmt.Sprintf("value.%d", j)
				a.set(name, value, tags, CardinalityLow)
				a.set(name, value, tags, CardinalityLow)
			}
		}
		a.count("count", 7, nil, CardinalityNotSet)
		a.gauge("gauge", 2.5, nil, CardinalityNotSet)
		metrics := a.flushMetrics()
		if len(metrics) != contexts*values+2 {
			t.Fatalf("cycle %d: got %d metrics", cycle, len(metrics))
		}
		seen := make(map[string]bool)
		var counts, gauges int
		for _, m := range metrics {
			switch m.metricType {
			case set:
				var i, j int
				if _, err := fmt.Sscanf(m.name, "set.%d", &i); err != nil || i < 0 || i >= contexts {
					t.Fatalf("unexpected set name: %q", m.name)
				}
				if _, err := fmt.Sscanf(m.svalue, "value.%d", &j); err != nil || j < 0 || j >= values {
					t.Fatalf("unexpected set value: %q", m.svalue)
				}
				if len(m.tags) != 1 || m.tags[0] != fmt.Sprintf("instance:%d", i) || m.rate != 1 || m.cardinality != CardinalityLow {
					t.Fatalf("unexpected set metadata: %+v", m)
				}
				key := m.name + "/" + m.svalue
				if seen[key] {
					t.Fatalf("duplicate set metric %s", key)
				}
				seen[key] = true
			case count:
				counts++
				if m.name != "count" || m.ivalue != 7 {
					t.Fatalf("unexpected count: %+v", m)
				}
			case gauge:
				gauges++
				if m.name != "gauge" || m.fvalue != 2.5 {
					t.Fatalf("unexpected gauge: %+v", m)
				}
			default:
				t.Fatalf("unexpected metric: %+v", m)
			}
		}
		if len(seen) != contexts*values || counts != 1 || gauges != 1 {
			t.Fatalf("missing metrics: sets=%d counts=%d gauges=%d", len(seen), counts, gauges)
		}
		if len(a.flushMetrics()) != 0 {
			t.Fatal("flushed metrics were not reset")
		}
		var telemetry Telemetry
		a.flushTelemetryMetrics(&telemetry)
		if telemetry.AggregationNbContextSet != uint64((cycle+1)*contexts) {
			t.Fatalf("incorrect set context telemetry: %d", telemetry.AggregationNbContextSet)
		}
	}
}

// Restore the detached read-only set maps between flushes to measure the actual
// flush path independently of creating and sampling contexts.
func BenchmarkAggregatorFlushSets(b *testing.B) {
	for _, tc := range []struct{ contexts, values int }{
		{1, 1}, {32, 1}, {1024, 1}, {128, 32}, {1024, 8}, {1, 4096},
	} {
		b.Run(fmt.Sprintf("Contexts%d_Values%d", tc.contexts, tc.values), func(b *testing.B) {
			a := newAggregator(nil, 0, 32)
			names := benchmarkMetricNames(tc.contexts)
			values := benchmarkMetricNames(tc.values)
			for _, name := range names {
				for _, v := range values {
					a.set(name, v, []string{"env:bench"}, CardinalityLow)
				}
			}
			maps := make([]setsMap, len(a.setShards))
			for i := range maps {
				maps[i] = a.setShards[i].sets
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				for j := range maps {
					a.setShards[j].sets = maps[j]
				}
				benchMetrics = a.flushMetrics()
			}
			if len(benchMetrics) != tc.contexts*tc.values {
				b.Fatalf("unexpected metric count: %d", len(benchMetrics))
			}
		})
	}
}
