package statsd

import (
	"math"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewCountMetric(t *testing.T) {
	c := newCountMetric("test", 21, []string{"tag1", "tag2"}, CardinalityLow)
	assert.Equal(t, c.value, int64(21))
	assert.Equal(t, c.name, "test")
	assert.Equal(t, c.tags, []string{"tag1", "tag2"})
	assert.Equal(t, c.cardinality, CardinalityLow)
}

func TestNewCountMetricWithTimestamp(t *testing.T) {
	c := newCountMetric("test", 21, []string{"tag1", "tag2"}, CardinalityLow)
	assert.Equal(t, c.value, int64(21))
	assert.Equal(t, c.name, "test")
	assert.Equal(t, c.tags, []string{"tag1", "tag2"})
	assert.Equal(t, c.cardinality, CardinalityLow)
}

func TestCountMetricSample(t *testing.T) {
	c := newCountMetric("test", 21, []string{"tag1", "tag2"}, CardinalityLow)
	c.sample(12)
	assert.Equal(t, c.value, int64(33))
	assert.Equal(t, c.name, "test")
	assert.Equal(t, c.tags, []string{"tag1", "tag2"})
	assert.Equal(t, c.cardinality, CardinalityLow)
}

func TestFlushUnsafeCountMetricSample(t *testing.T) {
	c := newCountMetric("test", 21, []string{"tag1", "tag2"}, CardinalityLow)
	m := c.flushUnsafe()
	assert.Equal(t, m.metricType, count)
	assert.Equal(t, m.ivalue, int64(21))
	assert.Equal(t, m.name, "test")
	assert.Equal(t, m.tags, []string{"tag1", "tag2"})
	assert.Equal(t, m.cardinality, CardinalityLow)

	c.sample(12)
	m = c.flushUnsafe()
	assert.Equal(t, m.metricType, count)
	assert.Equal(t, m.ivalue, int64(33))
	assert.Equal(t, m.name, "test")
	assert.Equal(t, m.tags, []string{"tag1", "tag2"})
	assert.Equal(t, m.cardinality, CardinalityLow)
}

func TestNewGaugeMetric(t *testing.T) {
	g := newGaugeMetric("test", 21, []string{"tag1", "tag2"}, CardinalityLow)
	assert.Equal(t, math.Float64frombits(g.value), float64(21))
	assert.Equal(t, g.name, "test")
	assert.Equal(t, g.tags, []string{"tag1", "tag2"})
	assert.Equal(t, g.cardinality, CardinalityLow)
}

func TestGaugeMetricSample(t *testing.T) {
	g := newGaugeMetric("test", 21, []string{"tag1", "tag2"}, CardinalityLow)
	g.sample(12)
	assert.Equal(t, math.Float64frombits(g.value), float64(12))
	assert.Equal(t, g.name, "test")
	assert.Equal(t, g.tags, []string{"tag1", "tag2"})
	assert.Equal(t, g.cardinality, CardinalityLow)
}

func TestNewGaugeMetricWithTimestamp(t *testing.T) {
	g := newGaugeMetric("test", 21, []string{"tag1", "tag2"}, CardinalityLow)
	assert.Equal(t, math.Float64frombits(g.value), float64(21))
	assert.Equal(t, g.name, "test")
	assert.Equal(t, g.tags, []string{"tag1", "tag2"})
	assert.Equal(t, g.cardinality, CardinalityLow)
}

func TestFlushUnsafeGaugeMetricSample(t *testing.T) {
	g := newGaugeMetric("test", 21, []string{"tag1", "tag2"}, CardinalityLow)
	m := g.flushUnsafe()
	assert.Equal(t, m.metricType, gauge)
	assert.Equal(t, m.fvalue, float64(21))
	assert.Equal(t, m.name, "test")
	assert.Equal(t, m.tags, []string{"tag1", "tag2"})
	assert.Equal(t, m.cardinality, CardinalityLow)

	g.sample(12)
	m = g.flushUnsafe()
	assert.Equal(t, m.metricType, gauge)
	assert.Equal(t, m.fvalue, float64(12))
	assert.Equal(t, m.name, "test")
	assert.Equal(t, m.tags, []string{"tag1", "tag2"})
	assert.Equal(t, m.cardinality, CardinalityLow)
}

func TestNewSetMetric(t *testing.T) {
	s := newSetMetric("test", "value1", []string{"tag1", "tag2"}, CardinalityLow)
	assert.Equal(t, s.data, map[string]struct{}{"value1": struct{}{}})
	assert.Equal(t, s.name, "test")
	assert.Equal(t, s.tags, []string{"tag1", "tag2"})
	assert.Equal(t, s.cardinality, CardinalityLow)
}

func TestSetMetricSample(t *testing.T) {
	s := newSetMetric("test", "value1", []string{"tag1", "tag2"}, CardinalityLow)
	s.sample("value2")
	assert.Equal(t, s.data, map[string]struct{}{"value1": struct{}{}, "value2": struct{}{}})
	assert.Equal(t, s.name, "test")
	assert.Equal(t, s.tags, []string{"tag1", "tag2"})
	assert.Equal(t, s.cardinality, CardinalityLow)
}

func TestFlushUnsafeSetMetricSample(t *testing.T) {
	s := newSetMetric("test", "value1", []string{"tag1", "tag2"}, CardinalityLow)
	m := s.flushUnsafe(nil)

	require.Len(t, m, 1)

	assert.Equal(t, m[0].metricType, set)
	assert.Equal(t, m[0].svalue, "value1")
	assert.Equal(t, m[0].name, "test")
	assert.Equal(t, m[0].tags, []string{"tag1", "tag2"})
	assert.Equal(t, m[0].cardinality, CardinalityLow)

	s.sample("value1")
	s.sample("value2")
	m = s.flushUnsafe(nil)

	sort.Slice(m, func(i, j int) bool {
		return strings.Compare(m[i].svalue, m[j].svalue) != 1
	})

	require.Len(t, m, 2)
	assert.Equal(t, m[0].metricType, set)
	assert.Equal(t, m[0].svalue, "value1")
	assert.Equal(t, m[0].name, "test")
	assert.Equal(t, m[0].tags, []string{"tag1", "tag2"})
	assert.Equal(t, m[0].cardinality, CardinalityLow)
	assert.Equal(t, m[1].metricType, set)
	assert.Equal(t, m[1].svalue, "value2")
	assert.Equal(t, m[1].name, "test")
	assert.Equal(t, m[1].tags, []string{"tag1", "tag2"})
	assert.Equal(t, m[1].cardinality, CardinalityLow)
}

func TestFlushUnsafeSetMetricAppend(t *testing.T) {
	s := newSetMetric("test", "value1", []string{"tag1"}, CardinalityLow)
	s.sample("value2")
	for _, capacity := range []int{1, 3} {
		metrics := make([]metric, 1, capacity)
		metrics[0] = metric{metricType: count, name: "prefix", ivalue: 42}
		prefix := metrics[0]
		original := &metrics[0]
		got := s.flushUnsafe(metrics)
		require.Len(t, got, 3)
		assert.Equal(t, prefix, got[0])
		if capacity == 3 {
			assert.Same(t, original, &got[0])
		}
		assert.ElementsMatch(t, []metric{
			{metricType: set, name: "test", svalue: "value1", tags: []string{"tag1"}, rate: 1, cardinality: CardinalityLow},
			{metricType: set, name: "test", svalue: "value2", tags: []string{"tag1"}, rate: 1, cardinality: CardinalityLow},
		}, got[1:])
		assert.Equal(t, got, (&setMetric{}).flushUnsafe(got))
	}
	assert.Nil(t, (&setMetric{}).flushUnsafe(nil))
}

func TestNewHistogramMetric(t *testing.T) {
	s := newHistogramMetric("test", 1.0, "tag1,tag2", 0, 1.0, CardinalityLow)
	assert.Equal(t, s.data, []float64{1.0})
	assert.Equal(t, s.name, "test")
	assert.Equal(t, s.tags, "tag1,tag2")
	assert.Equal(t, s.mtype, histogramAggregated)
	assert.Equal(t, s.cardinality, CardinalityLow)
}

func TestHistogramMetricSample(t *testing.T) {
	s := newHistogramMetric("test", 1.0, "tag1,tag2", 0, 1.0, CardinalityLow)
	s.sample(123.45)
	assert.Equal(t, s.data, []float64{1.0, 123.45})
	assert.Equal(t, s.name, "test")
	assert.Equal(t, s.tags, "tag1,tag2")
	assert.Equal(t, s.mtype, histogramAggregated)
	assert.Equal(t, s.cardinality, CardinalityLow)
}

func TestFlushUnsafeHistogramMetricSample(t *testing.T) {
	s := newHistogramMetric("test", 1.0, "tag1,tag2", 0, 1.0, CardinalityLow)
	m := s.flushUnsafe()

	assert.Equal(t, m.metricType, histogramAggregated)
	assert.Equal(t, m.fvalues, []float64{1.0})
	assert.Equal(t, m.name, "test")
	assert.Equal(t, m.stags, "tag1,tag2")
	assert.Nil(t, m.tags)
	assert.Equal(t, m.cardinality, CardinalityLow)

	s.sample(21)
	s.sample(123.45)
	m = s.flushUnsafe()

	assert.Equal(t, m.metricType, histogramAggregated)
	assert.Equal(t, m.fvalues, []float64{1.0, 21.0, 123.45})
	assert.Equal(t, m.name, "test")
	assert.Equal(t, m.stags, "tag1,tag2")
	assert.Nil(t, m.tags)
	assert.Equal(t, m.cardinality, CardinalityLow)
}

func TestNewDistributionMetric(t *testing.T) {
	s := newDistributionMetric("test", 1.0, "tag1,tag2", 0, 1.0, CardinalityLow)
	assert.Equal(t, s.data, []float64{1.0})
	assert.Equal(t, s.name, "test")
	assert.Equal(t, s.tags, "tag1,tag2")
	assert.Equal(t, s.mtype, distributionAggregated)
	assert.Equal(t, s.cardinality, CardinalityLow)
}

func TestDistributionMetricSample(t *testing.T) {
	s := newDistributionMetric("test", 1.0, "tag1,tag2", 0, 1.0, CardinalityLow)
	s.sample(123.45)
	assert.Equal(t, s.data, []float64{1.0, 123.45})
	assert.Equal(t, s.name, "test")
	assert.Equal(t, s.tags, "tag1,tag2")
	assert.Equal(t, s.mtype, distributionAggregated)
	assert.Equal(t, s.cardinality, CardinalityLow)
}

func TestFlushUnsafeDistributionMetricSample(t *testing.T) {
	s := newDistributionMetric("test", 1.0, "tag1,tag2", 0, 1.0, CardinalityLow)
	m := s.flushUnsafe()

	assert.Equal(t, m.metricType, distributionAggregated)
	assert.Equal(t, m.fvalues, []float64{1.0})
	assert.Equal(t, m.name, "test")
	assert.Equal(t, m.stags, "tag1,tag2")
	assert.Nil(t, m.tags)
	assert.Equal(t, m.cardinality, CardinalityLow)

	s.sample(21)
	s.sample(123.45)
	m = s.flushUnsafe()

	assert.Equal(t, m.metricType, distributionAggregated)
	assert.Equal(t, m.fvalues, []float64{1.0, 21.0, 123.45})
	assert.Equal(t, m.name, "test")
	assert.Equal(t, m.stags, "tag1,tag2")
	assert.Nil(t, m.tags)
	assert.Equal(t, m.cardinality, CardinalityLow)
}

func TestNewTimingMetric(t *testing.T) {
	s := newTimingMetric("test", 1.0, "tag1,tag2", 0, 1.0, CardinalityLow)
	assert.Equal(t, s.data, []float64{1.0})
	assert.Equal(t, s.name, "test")
	assert.Equal(t, s.tags, "tag1,tag2")
	assert.Equal(t, s.mtype, timingAggregated)
	assert.Equal(t, s.cardinality, CardinalityLow)
}

func TestTimingMetricSample(t *testing.T) {
	s := newTimingMetric("test", 1.0, "tag1,tag2", 0, 1.0, CardinalityLow)
	s.sample(123.45)
	assert.Equal(t, s.data, []float64{1.0, 123.45})
	assert.Equal(t, s.name, "test")
	assert.Equal(t, s.tags, "tag1,tag2")
	assert.Equal(t, s.mtype, timingAggregated)
	assert.Equal(t, s.cardinality, CardinalityLow)
}

func TestMaybeKeepSampleReplacesWithProbabilityOneOverK(t *testing.T) {
	// With maxSamples = 1, the reservoir is full as soon as the founding
	// sample lands, so the very next sample (k=2) must replace it with
	// probability 1/2, not with certainty.
	r := rand.New(rand.NewSource(1))
	var randLock sync.Mutex

	const trials = 20000
	replaced := 0
	for i := 0; i < trials; i++ {
		s := newHistogramMetric("test", 0, "", 1, 1.0, CardinalityLow)
		s.maybeKeepSample(1, r, &randLock)
		if s.data[0] == 1 {
			replaced++
		}
	}

	assert.InDelta(t, 0.5, float64(replaced)/float64(trials), 0.02)
}

func TestFlushUnsafeTimingMetricSample(t *testing.T) {
	s := newTimingMetric("test", 1.0, "tag1,tag2", 0, 1.0, CardinalityLow)
	m := s.flushUnsafe()

	assert.Equal(t, m.metricType, timingAggregated)
	assert.Equal(t, m.fvalues, []float64{1.0})
	assert.Equal(t, m.name, "test")
	assert.Equal(t, m.stags, "tag1,tag2")
	assert.Nil(t, m.tags)
	assert.Equal(t, m.cardinality, CardinalityLow)

	s.sample(21)
	s.sample(123.45)
	m = s.flushUnsafe()

	assert.Equal(t, m.metricType, timingAggregated)
	assert.Equal(t, m.fvalues, []float64{1.0, 21.0, 123.45})
	assert.Equal(t, m.name, "test")
	assert.Equal(t, m.stags, "tag1,tag2")
	assert.Nil(t, m.tags)
	assert.Equal(t, m.cardinality, CardinalityLow)
}
