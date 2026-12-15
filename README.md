# SketchRank

I developed SketchRank at VividCortex to answer questions like **which ten SQL statements consumed the most execution time during an incident?** The tricky part is that you usually pick the time window after the incident. I wanted a small index I could build in one pass as measurements arrived.

I published the [original blog post](https://misfra.me/2016/02/23/sketchrank/) in 2016. We implemented the algorithm and improved it. In 2017, we filed a [patent application](https://patents.google.com/patent/US20180336201A1/en) describing the generalized algorithm. The application has since been abandoned.

Years later, I asked GPT-6.3 Astra to take a fresh look at SketchRank. Could it prove the algorithm correct? Could a better algorithm safely skip more data using the same sketch?

**Lean verified that the generalized algorithm retrieves the exact top k under the assumptions below.** The more surprising result was that every candidate it keeps could actually be a winner in some dataset consistent with the sketch. To rule out more candidates before reading raw data, we needed more information.

[Read the paper (PDF)](paper.pdf) · [Explore the Lean proofs](proof/) · [Reproduce the benchmarks](benchmarks/README.md)

## Why record the winner?

Suppose A = (4, 0) and B = (0, 4) share a bucket, while C = (3, 3) occupies another. The first bucket’s maxima add to 8. Neither member scores more than 4. Picking only that bucket would miss C, the winner with 6.

My [original post](https://misfra.me/2016/02/23/sketchrank/) illustrates a single timestamp. The [generalized algorithm](https://patents.google.com/patent/US20180336201A1/en) records the winning ID alongside each maximum. That lets us compute two bounds for every series.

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

## What changed when we recorded second place?

GPT-6.3 Astra proposed a small extension. If the same series wins its bucket in every time bin of a query, the sum of the maxima is its exact score. The sum of the runner-up values bounds every other series in that bucket. If that bound falls below the current cutoff, we can finish the whole bucket without reading a single raw observation.

| Variant | What it records |
| --- | --- |
| SR | The maximum and winning ID per bucket and time bin, as in the generalized algorithm |
| SR-2 | Two independently hashed copies of SR |
| SR-Run | Consecutive wins and prefix sums of maxima and runner-up values |
| SR-Packed | A compact version of SR-Run using eight bytes per bucket per time bin |

The payoff depends on how often the leaders change. For a top-10 query over 64 bins on 10,000 series with persistent Zipf weights, enabling the runner-up bound cut SR-Run’s median query time from **15.87 µs to 3.03 µs**. With rotating leaders, the same change saved **zero raw reads**.

Across 40 in-memory benchmark settings and ten implementations, SR-Packed had the lowest median latency in 13 settings and SR-Run in seven. Prefix sums won on uniform noise for the 64-bin top-10 query. GroupMax is our temporal block-max baseline. We did not evaluate Block-Max WAND.

## Paper and benchmarks

[SketchRank: Space-Efficient Exact Top-k Queries over Streaming Time Series](paper.pdf) is an AI-assisted research draft. It has not been peer reviewed.

[Go code and reproduction instructions](benchmarks/README.md) · [All-method results](benchmarks/archive/comparison.csv) · [Runner-up experiment](benchmarks/archive/ablation-summary.csv) · [Archived measurements](benchmarks/archive/) · [LaTeX sources](paper/README.md)

```sh
(cd benchmarks && go test -v *.go)
bash paper/build.sh
```

The paper build regenerates the figures and table from the archived measurements and writes [paper.pdf](paper.pdf) at the repository root.
