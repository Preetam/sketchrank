# Reproducing the experiments

The published measurements are in [archive](archive/). Run the scripts here on Linux x86-64 with AVX2, Go 1.23.6 and Python 3.12 with NumPy 2.3.5 and pandas 2.2.3. The original single-threaded runs used CPU 1 on an AMD EPYC 9V74 virtual machine. Set CORE to an allowed logical CPU. No Go dependencies outside the standard library are needed.

```sh
# Replay the archived analysis without a new timing run
gzip -dc archive/timings.csv.gz >timings.csv
cp archive/ablation.csv .
python3 analysis.py
python3 summarize.py
# Rerun both timed experiments, writing new files outside archive/
CORE=1 bash run.sh
CORE=1 bash ablate.sh
# Optional streaming checks, ingestion microbenchmark and Lean audit
CORE=1 bash extra.sh
```

The first experiment compares ten methods. The second isolates the runner-up bound, with candidate scores, input arrays, width, query order within a pair's workload and heap implementation shared. Actual method execution order is shuffled. Disabled means the full sum of maxima bounds every nonleader. For the exact version, both prefix arrays contain the first-place prefix. For the packed version, every ratio byte is 255. The controls use the same query code and allocation sizes. This measures the value of tighter information at query time, not the cost of collecting it.

The CSVs record repeated query wall time in ns. In timings.csv, g is group size (irrelevant for scan, TA and prefix), index_bytes counts backing arrays only, and build_ns is repeated across queries sharing a build. In ablation.csv enabled is 0 or 1. Reads are original scalar observations summed during verification. The reported ratios are medians of disabled divided by enabled time. The scripts resample matched seeds and then queries, with replacement. See the [paper](../paper.pdf) for methodology and limitations. Raw input remains necessary for verification even when a particular query reads none of it.

The public [Server Machine Dataset](https://github.com/NetManAIOps/OmniAnomaly/tree/master/ServerMachineDataset) is redistributed in processed form under [its license](SMD-LICENSE). The file smd.bin contains the first 512 training samples for 38 channels on each of 28 machines. Values are scaled by 10,000, rounded and stored as little-endian uint32, item-major. See sources.txt for original file hashes and URLs. This is a replay by relative position, not an aligned production ranking workload.

**Benchmark scope.** GroupMax (called `block` in the data) is our temporal baseline. It ranks contiguous groups by sums of per-bin maxima. We did not benchmark Block-Max WAND or ParadeDB. The Lean proofs concern mathematical correctness and candidate selection. They imply no runtime advantage.
