package statsd

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestShouldSample(t *testing.T) {
	rates := []float64{0.01, 0.05, 0.1, 0.25, 0.5, 0.75, 0.9, 0.99, 1.0}
	// leave as 50000 rather than 50_000 as this breaks in Go 1.12
	iterations := 50000

	for _, rate := range rates {
		rate := rate // Capture range variable.
		t.Run(fmt.Sprintf("Rate %0.2f", rate), func(t *testing.T) {
			t.Parallel()

			worker := newWorker(newBufferPool(1, 1, 1), nil, "")
			count := 0
			for i := 0; i < iterations; i++ {
				if shouldSample(rate, worker.random, &worker.randomLock) {
					count++
				}
			}
			assert.InDelta(t, rate, float64(count)/float64(iterations), 0.01)
		})
	}
}

func BenchmarkShouldSample(b *testing.B) {
	b.RunParallel(func(pb *testing.PB) {
		worker := newWorker(newBufferPool(1, 1, 1), nil, "")
		for pb.Next() {
			shouldSample(0.1, worker.random, &worker.randomLock)
		}
	})
}

func initWorker(bufferSize int) (*bufferPool, *sender, *worker) {
	return initWorkerWithContainerID(bufferSize, "")
}

func initWorkerWithContainerID(bufferSize int, containerID string) (*bufferPool, *sender, *worker) {
	pool := newBufferPool(10, bufferSize, 5)
	// manually create the sender so the sender loop is not started. All we
	// need is the queue
	s := &sender{
		queue: make(chan *statsdBuffer, 10),
		pool:  pool,
	}

	w := newWorker(pool, s, containerID)
	return pool, s, w
}

func testWorker(t *testing.T, m metric, expectedBuffer string) {
	_, s, w := initWorker(100)

	err := w.processMetric(m)
	assert.Nil(t, err)

	w.flush()
	data := <-s.queue
	assert.Equal(t, expectedBuffer, string(data.buffer))

}

func TestWorkerGauge(t *testing.T) {
	testWorker(
		t,
		metric{
			metricType: gauge,
			namespace:  "namespace.",
			globalTags: []string{"globalTags", "globalTags2"},
			name:       "test_gauge",
			fvalue:     21,
			tags:       []string{"tag1", "tag2"},
			rate:       1,
		},
		"namespace.test_gauge:21|g|#globalTags,globalTags2,tag1,tag2\n",
	)
}

func TestWorkerGaugeWithTimestamp(t *testing.T) {
	testWorker(
		t,
		metric{
			metricType: gauge,
			namespace:  "namespace.",
			globalTags: []string{"globalTags", "globalTags2"},
			name:       "test_gauge",
			fvalue:     21,
			tags:       []string{"tag1", "tag2"},
			rate:       1,
			timestamp:  1658997712,
		},
		"namespace.test_gauge:21|g|#globalTags,globalTags2,tag1,tag2|T1658997712\n",
	)
}

func TestWorkerCount(t *testing.T) {
	testWorker(
		t,
		metric{
			metricType: count,
			namespace:  "namespace.",
			globalTags: []string{"globalTags", "globalTags2"},
			name:       "test_count",
			ivalue:     21,
			tags:       []string{"tag1", "tag2"},
			rate:       1,
		},
		"namespace.test_count:21|c|#globalTags,globalTags2,tag1,tag2\n",
	)
}

func TestWorkerCountWithTimestamp(t *testing.T) {
	testWorker(
		t,
		metric{
			metricType: count,
			namespace:  "namespace.",
			globalTags: []string{"globalTags", "globalTags2"},
			name:       "test_count",
			ivalue:     21,
			tags:       []string{"tag1", "tag2"},
			rate:       1,
			timestamp:  1658997712,
		},
		"namespace.test_count:21|c|#globalTags,globalTags2,tag1,tag2|T1658997712\n",
	)
}
func TestWorkerHistogram(t *testing.T) {
	testWorker(
		t,
		metric{
			metricType: histogram,
			namespace:  "namespace.",
			globalTags: []string{"globalTags", "globalTags2"},
			name:       "test_histogram",
			fvalue:     21,
			tags:       []string{"tag1", "tag2"},
			rate:       1,
		},
		"namespace.test_histogram:21|h|#globalTags,globalTags2,tag1,tag2\n",
	)
}

func TestWorkerDistribution(t *testing.T) {
	testWorker(
		t,
		metric{
			metricType: distribution,
			namespace:  "namespace.",
			globalTags: []string{"globalTags", "globalTags2"},
			name:       "test_distribution",
			fvalue:     21,
			tags:       []string{"tag1", "tag2"},
			rate:       1,
		},
		"namespace.test_distribution:21|d|#globalTags,globalTags2,tag1,tag2\n",
	)
}

func TestWorkerSet(t *testing.T) {
	testWorker(
		t,
		metric{
			metricType: set,
			namespace:  "namespace.",
			globalTags: []string{"globalTags", "globalTags2"},
			name:       "test_set",
			svalue:     "value:1",
			tags:       []string{"tag1", "tag2"},
			rate:       1,
		},
		"namespace.test_set:value:1|s|#globalTags,globalTags2,tag1,tag2\n",
	)
}

func TestWorkerTiming(t *testing.T) {
	testWorker(
		t,
		metric{
			metricType: timing,
			namespace:  "namespace.",
			globalTags: []string{"globalTags", "globalTags2"},
			name:       "test_timing",
			fvalue:     1.2,
			tags:       []string{"tag1", "tag2"},
			rate:       1,
		},
		"namespace.test_timing:1.200000|ms|#globalTags,globalTags2,tag1,tag2\n",
	)
}

func TestWorkerHistogramAggregated(t *testing.T) {
	testWorker(
		t,
		metric{
			metricType: histogramAggregated,
			namespace:  "namespace.",
			globalTags: []string{"globalTags", "globalTags2"},
			name:       "test_histogram",
			fvalues:    []float64{1.2},
			stags:      "tag1,tag2",
			rate:       1,
		},
		"namespace.test_histogram:1.2|h|#globalTags,globalTags2,tag1,tag2\n",
	)
}

func TestWorkerHistogramAggregatedMultiple(t *testing.T) {
	_, s, w := initWorker(100)

	m := metric{
		metricType: histogramAggregated,
		namespace:  "namespace.",
		globalTags: []string{"globalTags", "globalTags2"},
		name:       "test_histogram",
		fvalues:    []float64{1.1, 2.2, 3.3, 4.4},
		stags:      "tag1,tag2",
		rate:       1,
	}
	err := w.processMetric(m)
	assert.Nil(t, err)

	w.flush()
	data := <-s.queue
	assert.Equal(t, "namespace.test_histogram:1.1:2.2:3.3:4.4|h|#globalTags,globalTags2,tag1,tag2\n", string(data.buffer))

	// reducing buffer size so not all values fit in one packet
	_, s, w = initWorker(70)

	err = w.processMetric(m)
	assert.Nil(t, err)

	w.flush()
	data = <-s.queue
	assert.Equal(t, "namespace.test_histogram:1.1:2.2|h|#globalTags,globalTags2,tag1,tag2\n", string(data.buffer))
	data = <-s.queue
	assert.Equal(t, "namespace.test_histogram:3.3:4.4|h|#globalTags,globalTags2,tag1,tag2\n", string(data.buffer))
}

func TestWorkerDistributionAggregated(t *testing.T) {
	testWorker(
		t,
		metric{
			metricType: distributionAggregated,
			namespace:  "namespace.",
			globalTags: []string{"globalTags", "globalTags2"},
			name:       "test_distribution",
			fvalues:    []float64{1.2},
			stags:      "tag1,tag2",
			rate:       1,
		},
		"namespace.test_distribution:1.2|d|#globalTags,globalTags2,tag1,tag2\n",
	)
}

func TestWorkerAggregateRetry(t *testing.T) {
	const first = "latency:1|d|#env:test\n"
	for _, tc := range []struct {
		name    string
		batches [][]float64
		wantErr error
	}{
		// A full packet must be flushed to make room for the next batch.
		{"full packet", [][]float64{{1}, {2}}, nil},
		// The first two values each fill a packet. The last cannot fit even
		// in an empty packet, so replaying the batch would duplicate both.
		{"oversized after split", [][]float64{{1, 2, 3.75}}, errBufferFull},
		{"oversized first", [][]float64{{3.75, 1, 2}}, errBufferFull},
		{"oversized between valid samples", [][]float64{{1, 3.75, 2}}, errBufferFull},
		{"consecutive oversized samples", [][]float64{{1, 3.75, 4.25, 2}}, errBufferFull},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, s, w := initWorker(len(first))
			for _, values := range tc.batches {
				err := w.processMetric(metric{
					metricType: distributionAggregated,
					name:       "latency",
					fvalues:    values,
					stags:      "env:test",
					rate:       1,
				})
				assert.Equal(t, tc.wantErr, err)
			}
			w.flush()
			if !assert.Len(t, s.queue, 2) {
				return
			}
			assert.Equal(t, first, string((<-s.queue).buffer))
			assert.Equal(t, "latency:2|d|#env:test\n", string((<-s.queue).buffer))
		})
	}
}

func TestWorkerAggregatedRateSize(t *testing.T) {
	for _, tc := range []struct {
		rate float64
		wire string
	}{
		{0.5, "0.5"},
		{1e-20, "0.00000000000000000001"},
	} {
		t.Run(tc.wire, func(t *testing.T) {
			suffix := "|d|@" + tc.wire + "|#env:test\n"
			// Each payload fits one value exactly. Both must survive the split.
			_, s, w := initWorker(len("latency:1" + suffix))
			err := w.processMetric(metric{
				metricType: distributionAggregated,
				name:       "latency",
				fvalues:    []float64{1, 2},
				stags:      "env:test",
				rate:       tc.rate,
			})
			if err != nil {
				t.Fatal(err)
			}
			w.flush()
			if !assert.Len(t, s.queue, 2) {
				return
			}
			assert.Equal(t, "latency:1"+suffix, string((<-s.queue).buffer))
			assert.Equal(t, "latency:2"+suffix, string((<-s.queue).buffer))
		})
	}
}

func TestWorkerDistributionAggregatedMultiple(t *testing.T) {
	_, s, w := initWorker(100)

	m := metric{
		metricType: distributionAggregated,
		namespace:  "namespace.",
		globalTags: []string{"globalTags", "globalTags2"},
		name:       "test_distribution",
		fvalues:    []float64{1.1, 2.2, 3.3, 4.4},
		stags:      "tag1,tag2",
		rate:       1,
	}
	err := w.processMetric(m)
	assert.Nil(t, err)

	w.flush()
	data := <-s.queue
	assert.Equal(t, "namespace.test_distribution:1.1:2.2:3.3:4.4|d|#globalTags,globalTags2,tag1,tag2\n", string(data.buffer))

	// reducing buffer size so not all values fit in one packet
	_, s, w = initWorker(72)

	err = w.processMetric(m)
	assert.Nil(t, err)

	w.flush()
	data = <-s.queue
	assert.Equal(t, "namespace.test_distribution:1.1:2.2|d|#globalTags,globalTags2,tag1,tag2\n", string(data.buffer))
	data = <-s.queue
	assert.Equal(t, "namespace.test_distribution:3.3:4.4|d|#globalTags,globalTags2,tag1,tag2\n", string(data.buffer))
}

func TestWorkerHistogramAggregatedMultipleWithContainerID(t *testing.T) {
	m := metric{
		metricType: histogramAggregated,
		namespace:  "namespace.",
		globalTags: []string{"globalTags", "globalTags2"},
		name:       "test_histogram",
		fvalues:    []float64{1.1, 2.2, 3.3, 4.4},
		stags:      "tag1,tag2",
		rate:       1,
	}

	// maxSize=82: single-value packet = 80 bytes (≤82), all-4 packet = 92 bytes (>82 — bug)
	_, s, w := initWorkerWithContainerID(82, "container-id")
	err := w.processMetric(m)
	assert.Nil(t, err)
	w.flush()

	data := <-s.queue
	assert.Equal(t, "namespace.test_histogram:1.1|h|#globalTags,globalTags2,tag1,tag2|c:container-id\n", string(data.buffer))
	data = <-s.queue
	assert.Equal(t, "namespace.test_histogram:2.2|h|#globalTags,globalTags2,tag1,tag2|c:container-id\n", string(data.buffer))
	data = <-s.queue
	assert.Equal(t, "namespace.test_histogram:3.3|h|#globalTags,globalTags2,tag1,tag2|c:container-id\n", string(data.buffer))
	data = <-s.queue
	assert.Equal(t, "namespace.test_histogram:4.4|h|#globalTags,globalTags2,tag1,tag2|c:container-id\n", string(data.buffer))
}

func TestWorkerHistogramAggregatedMultipleWithExternalEnv(t *testing.T) {
	patchExternalEnv("prod")
	defer resetExternalEnv()

	m := metric{
		metricType:      histogramAggregated,
		namespace:       "namespace.",
		globalTags:      []string{"globalTags", "globalTags2"},
		name:            "test_histogram",
		fvalues:         []float64{1.1, 2.2, 3.3, 4.4},
		stags:           "tag1,tag2",
		rate:            1,
		originDetection: true,
	}

	// maxSize=83: 3-value packet = 80 bytes (≤83), all-4 packet = 84 bytes (>83 — bug)
	_, s, w := initWorker(83)
	err := w.processMetric(m)
	assert.Nil(t, err)
	w.flush()

	data := <-s.queue
	assert.Equal(t, "namespace.test_histogram:1.1:2.2:3.3|h|#globalTags,globalTags2,tag1,tag2|e:prod\n", string(data.buffer))
	data = <-s.queue
	assert.Equal(t, "namespace.test_histogram:4.4|h|#globalTags,globalTags2,tag1,tag2|e:prod\n", string(data.buffer))
}

func TestWorkerHistogramAggregatedMultipleWithCardinality(t *testing.T) {
	m := metric{
		metricType:  histogramAggregated,
		namespace:   "namespace.",
		globalTags:  []string{"globalTags", "globalTags2"},
		name:        "test_histogram",
		fvalues:     []float64{1.1, 2.2, 3.3, 4.4},
		stags:       "tag1,tag2",
		rate:        1,
		cardinality: CardinalityLow,
	}

	// maxSize=85: 3-value packet = 82 bytes (≤85), all-4 packet = 86 bytes (>85 — bug)
	_, s, w := initWorker(85)
	err := w.processMetric(m)
	assert.Nil(t, err)
	w.flush()

	data := <-s.queue
	assert.Equal(t, "namespace.test_histogram:1.1:2.2:3.3|h|#globalTags,globalTags2,tag1,tag2|card:low\n", string(data.buffer))
	data = <-s.queue
	assert.Equal(t, "namespace.test_histogram:4.4|h|#globalTags,globalTags2,tag1,tag2|card:low\n", string(data.buffer))
}

func TestWorkerMultipleDifferentDistributionAggregated(t *testing.T) {
	// first metric will fit but not the second one
	_, s, w := initWorker(160)

	m := metric{
		metricType: distributionAggregated,
		namespace:  "namespace.",
		globalTags: []string{"globalTags", "globalTags2"},
		name:       "test_distribution",
		fvalues:    []float64{1.1, 2.2, 3.3, 4.4},
		stags:      "tag1,tag2",
		rate:       1,
	}
	err := w.processMetric(m)
	assert.Nil(t, err)
	m = metric{
		metricType: distributionAggregated,
		namespace:  "namespace.",
		globalTags: []string{"globalTags", "globalTags2"},
		name:       "test_distribution_2",
		fvalues:    []float64{1.1, 2.2, 3.3, 4.4},
		stags:      "tag1,tag2",
		rate:       1,
	}
	err = w.processMetric(m)
	assert.Nil(t, err)

	w.flush()
	data := <-s.queue
	assert.Equal(t, "namespace.test_distribution:1.1:2.2:3.3:4.4|d|#globalTags,globalTags2,tag1,tag2\nnamespace.test_distribution_2:1.1:2.2:3.3|d|#globalTags,globalTags2,tag1,tag2\n", string(data.buffer))
	data = <-s.queue
	assert.Equal(t, "namespace.test_distribution_2:4.4|d|#globalTags,globalTags2,tag1,tag2\n", string(data.buffer))
}
