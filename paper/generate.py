import csv, math
def rows(file):
    with open(file+'.csv') as f:
        return list(csv.DictReader(f))
def label(r):
    if r['dist']=='zipf1':
        return 'Zipf (%dK)'%(int(r['n'])//1000)
    return dict(clustered='Clustered',lognormal='Log-normal',persistent='Fixed',rotate8='Rotating',seasonal='Seasonal',smd='SMD',sparse90='Sparse',uniform='Uniform')[r['dist']]
names=['Zipf (10K)','Zipf (100K)','Clustered','Log-normal','Seasonal','Fixed','Rotating','Sparse','Uniform','SMD']
with open('latency.tex','w') as f:
    for r in sorted(rows('comparison'),key=lambda r:names.index(label(r))):
        if (r['q'],r['k'])!=('64','10'): continue
        vals=[float(r[c]) for c in 'scan prefix block hashmax cm2 ta sr sr2 winner packed'.split()]
        print(label(r),'&',' & '.join((r'{\setlength{\fboxsep}{1.3pt}\colorbox{cyan!19}{\textbf{%.2f}}}' if v==min(vals) else '%.2f')%v for v in vals),r'\\',file=f)
with open('effect.tex','w') as f:
    def out(s):print(s,file=f)
    def x(v):return .24+1.32*math.log(float(v))
    def mark(a,b,run):
        out(r'\draw[fill=%s] (%.4f,%.3f) '%('black' if run else 'white',a,b)+(r'circle[radius=1.35pt];' if run else r'++(-1.4pt,-1.4pt) rectangle ++(2.8pt,2.8pt);'))
    out(r'\begin{tikzpicture}[x=1cm,y=.5cm,font=\footnotesize]')
    for v in [1,2,5,10,20,50]:
        out(r'\draw[black!%d] (%.4f,.5)--(%.4f,8.5); \node[below] at (%.4f,.5) {$%d\times$};'%(60 if v==1 else 15,x(v),x(v),x(v),v))
    for a,s in [(1,'SR-Run'),(3,'SR-Packed')]:
        mark(a,9,s=='SR-Run')
        out(r'\node[right] at (%d,9) {%s};'%(a,s))
    data=rows('ablation-summary')
    for y,n in enumerate(reversed([n for n in names if n in map(label,data)]),1):
        out(r'\node[left] at (0,%d) {%s};'%(y,n))
        for r in data:
            if label(r)!=n: continue
            run=r['method']=='winner'
            b=y+(.145 if run else -.145)
            out(r'\draw[line width=.6pt] (%.4f,%.3f)--(%.4f,%.3f);'%(x(r['lo']),b,x(r['hi']),b))
            mark(x(r['speedup']),b,run)
    out(r'\end{tikzpicture}')
