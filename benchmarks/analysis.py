import numpy as np,pandas as pd
x=pd.read_csv('timings.csv')
assert len(x)==140000 and x.groupby(['dist','q','k','seed','trial']).start.nunique().max()==1
keys=['dist','n','q','k']
train=x.seed.isin([17,101])
m=x[train].groupby(keys+['method','g']).ns.median().reset_index()
opt=m.loc[m.groupby(keys+['method']).ns.idxmin()].drop(columns='ns')
test=x[~train].merge(opt,validate='many_to_one')
assert len(test)==24000
tab=test.groupby(keys+['method','g']).agg(p50_ns=('ns','median'),p95_ns=('ns',lambda y:y.quantile(.95)),index_bytes=('index_bytes','median'),build_ns=('build_ns','median'),mean_raw=('reads','mean'),zero_read_fraction=('reads',lambda y:(y==0).mean())).reset_index()
tab.to_csv('selected.csv',index=False)
rows=[]
rng=np.random.default_rng(199)
for k,g in test.groupby(keys):
 a=g.pivot(index=['seed','trial'],columns='method',values='ns')
 assert a.shape==(60,10) and not a.isna().any().any()
 v=a.median()
 best=v.drop('packed').idxmin()
 picks=(rng.integers(3,size=(2000,3,1))*20+rng.integers(20,size=(2000,3,20))).reshape(2000,-1)
 b=np.median(a.to_numpy()[picks],axis=1)
 i=list(a.columns).index('packed')
 ratios=np.delete(b,i,axis=1).min(axis=1)/b[:,i]
 lo,hi=np.quantile(ratios,[.025,.975])
 rows.append(dict(zip(keys,k))|{s:v[s]/1000 for s in v.index}|dict(fastest_baseline=best,speedup=v[best]/v.packed,lo=lo,hi=hi))
r=pd.DataFrame(rows)
r.to_csv('comparison.csv',index=False)
print('faster than each baseline:',(r.speedup>1).sum(),'of',len(r),'lower limit >1:',(r.lo>1).sum())
print(r.query('q==64 and k==10').round(2).to_string(index=False))
print(r.groupby(['q','k']).speedup.apply(lambda x:(x>1).sum()))
print('Tuned wins by method')
for meth in x.method.unique():
 if meth!='packed':print(meth,sum(r.packed<r[meth]),np.exp(np.log(r[meth]/r.packed).mean()))
same=x[(~train)&(x.g==32)].pivot_table(index=keys,columns='method',values='ns',aggfunc='median')
same.to_csv('same_width.csv')
print('At width 32')
for meth in ['sr','winner','block']:print(meth,sum(same.packed<same[meth]),np.exp(np.log(same[meth]/same.packed).mean()))
