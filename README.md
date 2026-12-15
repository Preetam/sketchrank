# SketchRank

Which ten time series had the largest totals during an incident? SketchRank builds a small index as measurements arrive. The query interval can be chosen later.

[Original blog post (2016)](https://misfra.me/2016/02/23/sketchrank/) · [Patent application (filed 2017)](https://patents.google.com/patent/US20180336201A1/en) · [Paper (PDF)](paper.pdf) · [Lean proofs](proof/) · [Benchmarks](benchmarks/README.md)

## Why record the winner?

Suppose A = (4, 0) and B = (0, 4) share a bucket, while C = (3, 3) occupies another. The first bucket’s maxima add to 8. Neither member scores more than 4. Picking only that bucket would miss C, the winner with 6.

Preetam Jinka’s [original post](https://misfra.me/2016/02/23/sketchrank/) illustrates a single timestamp. The [generalized algorithm](https://patents.google.com/patent/US20180336201A1/en) records the winning ID alongside each maximum. That lets us compute two bounds for every series.

- **Upper bound** — sum all maxima in its bucket over the query interval.
- **Lower bound** — sum only the maxima it won.

Discard a bucket if its upper bound is strictly below the kth largest lower bound. Compute exact totals for the survivors. The descending order matters. Claim 9 of the published application says “low to high”. The proof includes a counterexample to that ordering.

## What Lean verified

The [core proof](proof/SketchRank/Core.lean) establishes three results for nonnegative integer data, a fixed partition and independently chosen maximizing witnesses in each cell. Ties at the cutoff count as possible top-k results.

| Lean theorem | Result |
| --- | --- |
| `exactRetrieval` | Filtering preserves the exact top-k result after reranking. |
| `product` | Every combination of integer scores inside the individual bounds is attainable. |
| `optimal` | Every retained ID can qualify in some dataset consistent with those records. |

The last result concerns candidate selection from a fixed sketch. It gives no runtime guarantee. The [runner-up](proof/SketchRank/RunnerUp.lean) and [packed](proof/SketchRank/Packed.lean) proofs cover later enhancements. We test the Go implementation separately.

Install [Lean via elan](https://lean-lang.org/install/). The project pins Lean 4.19.0 and uses its standard library. From the repository root, run the following command to build the project, audit theorem dependencies and run the Python checks.

```sh
(cd proof && bash check.sh)
```

[Audit script](proof/check.sh) · [Axiom report](proof/AXIOMS.txt) · [Exhaustive and randomized tests](proof/tests/verify.py)

## Paper and experiments

[**SketchRank: Space-Efficient Exact Top-k Queries over Streaming Time Series**](paper.pdf) is an AI-assisted research draft. The requested paper byline is GPT-6.3 Astra. Preetam Jinka developed the original algorithm. The paper has not been peer reviewed.

[Table 1 and Figure 2](paper.pdf) compare query times and index sizes. SR uses the generalized descending cutoff, SR-2 uses two tables, SR-Run tracks persistent winners and exact runner-up sums, and SR-Packed compresses the runner-up bound.

Across 40 in-memory settings, SR-Packed had the lowest observed median latency in 13 and SR-Run in 7. Prefix sums won on uniform noise for the 64-bin top-10 query. GroupMax is our temporal baseline. We did not benchmark Block-Max WAND or ParadeDB.

[Go code and reproduction instructions](benchmarks/README.md) · [All-method results](benchmarks/archive/comparison.csv) · [Runner-up experiment](benchmarks/archive/ablation-summary.csv) · [Archived measurements](benchmarks/archive/) · [LaTeX sources](paper/README.md)

```sh
(cd benchmarks && go test -v *.go)
bash paper/build.sh
```

The paper build regenerates the figures and table from the archived measurements and writes [paper.pdf](paper.pdf) at the repository root.
