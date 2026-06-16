// Package collector orchestrates one collection cycle.
//
// The concrete query/transform logic is intentionally left as stubs because
// the Region query contract has not yet been validated (tasks B1/B8/B10).
// Cycle provides the scheduler.Collector implementation that wires a QueryFunc
// into the exporter and selfmetrics packages.
package collector
