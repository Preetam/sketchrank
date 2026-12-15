"""Paired percentile bootstrap, resampling seeds then trial indices."""
import numpy as np
import pandas as pd

x = pd.read_csv("ablation.csv")
assert len(x) == 6400 and (x.ns > 0).all()
assert x.groupby(["dist","n","seed","trial"]).start.nunique().max() == 1
rng = np.random.default_rng(1427)
rows = []
for (dist,n,g,method), data in x.groupby(["dist","n","g","method"]):
    p = data.pivot(index=["seed","trial"],columns="enabled",values="ns")
    assert p.shape == (200,2) and not p.isna().any().any()
    picks = (rng.integers(5,size=(4000,5,1))*40 +
             rng.integers(40,size=(4000,5,40))).reshape(4000,-1)
    samples = np.median(p.to_numpy()[picks],axis=1)
    lo,hi = np.percentile(samples[:,0]/samples[:,1],[2.5,97.5])
    off,on = p.median().tolist()
    reads = data.groupby("enabled").raw_reads
    rows.append(dict(dist=dist,n=n,g=g,method=method,off_us=off/1000,
                     on_us=on/1000,speedup=off/on,lo=lo,hi=hi,
                     off_mean_reads=reads.mean()[0],on_mean_reads=reads.mean()[1],
                     on_zero_read_fraction=reads.apply(lambda s:(s==0).mean())[1]))
out = pd.DataFrame(rows)
out.to_csv("ablation-summary.csv",index=False,float_format="%.8g")
print(out.round(3).to_string(index=False))
