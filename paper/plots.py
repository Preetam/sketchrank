import csv,gzip,statistics as st,collections
import matplotlib as mpl
mpl.use('Agg')
import matplotlib.pyplot as p
p.rcParams.update({'font.family':'serif','font.size':8,'pdf.fonttype':42,'axes.spines.top':False,'axes.spines.right':False})
fig,((a,b),(c,d))=p.subplots(2,2,figsize=(6.8,4.95))
fig.subplots_adjust(left=.09,right=.98,top=.82,bottom=.1,wspace=.32,hspace=.68)
data=collections.defaultdict(list)
with gzip.open('timings.csv.gz','rt') as f:
 for r in csv.DictReader(f):
  if r['seed'] not in ['17','101'] and r['q']=='64' and r['k']=='10' and r['dist']=='zipf1':
   data[r['method'],int(r['n']),int(r['g'])].append(r)
sel={(r['method'],r['dist'],int(r['n'])):float(r['p50_ns'])/1000 for r in csv.DictReader(open('selected.csv')) if r['q']=='64' and r['k']=='10'}
for i,(m,name,col,marker) in enumerate(zip(['packed','winner','block','prefix','ta'],['SR-Packed','SR-Run','GroupMax','Prefix','TA'],['#006585','#ce5717','#383838','#804399','#438343'],'os^DX')):
 kw=dict(color=col,marker=marker,ms=4,lw=1.1,label=name)
 points=[]
 for (method,n,g),rs in data.items():
  if method!=m:continue
  assert len(rs)==60
  points.append((int(rs[0]['index_bytes'])/1e6,st.median(int(r['ns']) for r in rs)/1000,100*st.mean(int(r['reads']) for r in rs)/(64*n),n))
 for n,ax in [(100000,a),(10000,b)]:
  pts=sorted(t for t in points if t[3]==n)
  if ax==b and i>=3:continue
  ax.plot([t[0]*(1 if ax==a else 100) for t in pts],[t[1] if ax==a else t[2] for t in pts],**kw)
 c.plot([0,1],[sel[m,'zipf1',n] for n in (10000,100000)],**kw)
 d.plot([j+(i-3)*.105 for j in range(4)],[sel[m,w,10000] for w in ['persistent','rotate8','sparse90','uniform']],ls='none',**kw)
for j,(m,name,color,marker) in enumerate([('sr','SR (patent)','#9c2852','P'),('sr2','SR-2','#425dc4','v')]):
 kw=dict(color=color,marker=marker,ms=5,label=name,ls='none')
 row=next(r for r in csv.DictReader(open('selected.csv')) if (r['method'],r['dist'],r['n'],r['q'],r['k'])==(m,'zipf1','100000','64','10'))
 a.plot(float(row['index_bytes'])/1e6,sel[m,'zipf1',100000],**kw)
 c.plot([0,1],[sel[m,'zipf1',n] for n in (10000,100000)],**dict(kw,ls='--',lw=1))
 d.plot([i+(j+2)*.105 for i in range(4)],[sel[m,w,10000] for w in ['persistent','rotate8','sparse90','uniform']],**kw)
for ax,t,x,y in zip([a,b,c,d],['(a) Index cost · Zipf, 100K','(b) Verification cost · Zipf, 10K','(c) Cardinality · Zipf','(d) Workload · 10K'],['← Less storage (MB)','← Fewer index bytes per series','Number of series',''],['← Faster (µs)','← Fewer raw reads (%)','← Faster (µs)','← Faster (µs)']):
 ax.set_title(t,loc='left',fontsize=9)
 ax.set_xlabel(x);ax.set_ylabel(y);ax.grid(axis='y',alpha=.22)
 if ax in [a,b]:ax.set_xscale('log')
 if ax!=b:ax.set_yscale('log')
c.set_xticks([0,1],['10,000','100,000']);c.margins(x=.12)
d.set_xticks(range(4),['Fixed','Rotating','Sparse','Uniform'])
h,l=a.get_legend_handles_labels()
order=[5,2,6,3,1,4,0]
fig.legend([h[i] for i in order],[l[i] for i in order],loc='upper center',ncol=4,frameon=False)
fig.savefig('tradeoffs.pdf')
