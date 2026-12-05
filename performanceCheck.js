// javascript benchmark  node:perf_hooks

const {performance} = require("node:perf_hooks");

const map = new Map();
const count = 100_000;

const startInsert = performance.now();

for(let i=0;  i< count; i++){
map.set(`user-${i}`, { id: i, name: `User ${i}`});
}

const endInsertion = performance.now();

console.log("Insertion duration:", endInsert - startInsert, "ms");

const startLookup = performance.now();

for(let i =0; i<count; i++){
map.get(`user-${i}`);
}

const endLookup = performance.now();

console.log("Lookup duration: ", endLookup - startLookup, "ms");


// Mistake 1: Measuring only one run.

// One run can be affected by:
// - JIT compilation.
// - Garbage collection.
// - Operating-system scheduling.
// - CPU frequency changes.
// - Other processes.
// Run multiple trials and compare distributions.

// Mistake 2: Benchmarking different workloads.

// If one map stores 100,000 short keys and another stores 100,000 long keys, you are not measuring the same workload.

// Mistake 3: Including setup time unintentionally.

// If you want to measure lookup, build the map before starting the lookup timer.

// Mistake 4: Assuming a benchmark result proves general superiority.

// A result is evidence about the tested workload and environment, not every possible workload.
