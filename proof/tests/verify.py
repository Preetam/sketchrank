"""Run without -O. Enumeration uses actual tables, not interval witnesses."""
import itertools as it
import random
from collections import defaultdict
from math import prod
assert __debug__
def sketch(x,h):
    groups = [[i for i,b in enumerate(h) if b==j] for j in sorted(set(h))]
    for row in x:
        yield tuple((max(row[i] for i in g),tuple(i for i in g if row[i]==max(row[q] for q in g))) for g in groups)

def endpoints(s,h):
    L=[0]*len(h)
    U=dict.fromkeys(sorted(set(h)),0)
    for row in s:
        for b,(m,w) in zip(U,row):
            U[b]+=m
            L[w]+=m
    return L,[U[b] for b in h]

def top(v,k,ids):
    order=sorted(ids,key=lambda i:-v[i])
    return {i for i in order if k and v[i]>=v[order[min(k,len(order))-1]]}

def check(s,h,scores,complete):
    l,u=endpoints(s,h)
    if complete:
        assert scores==set(it.product(*(range(a,b+1) for a,b in zip(l,u))))
    n=len(h)
    for k in range(n+2):
        threshold=sorted(l,reverse=True)[min(n,k)-1] if k else float('inf')
        keep={i for i in range(n) if u[i]>=threshold}
        possible=set()
        for v in scores:
            assert all(a<=z<=b for a,z,b in zip(l,v,u))
            w=top(v,k,range(n))
            assert top(v,k,keep)==w
            possible.update(w)
        if complete: assert possible==keep

def exhaustive(n,t,d,b):
    count=groups=0
    for h in it.product(range(b),repeat=n):
        worlds=defaultdict(set)
        for x in it.product(list(it.product(range(d),repeat=n)),repeat=t):
            count+=1
            v=tuple(map(sum,zip(*x))) if t else (0,)*n
            choices=[list(it.product(*[[(m,w) for w in ws] for m,ws in row])) for row in sketch(x,h)]
            for s in it.product(*choices): worlds[s].add(v)
        for s,vs in worlds.items(): check(s,h,vs,True)
        groups+=len(worlds)
    print((n,t,d,b),count,'table/hash pairs',groups,'sketch/hash pairs')

def random_tests():
    rng=random.Random(20160223)
    for _ in range(2000):
        n=rng.randint(1,18)
        b=rng.randint(1,25)
        h=[rng.randrange(b) for i in range(n)]
        x=[[rng.choice([0,0,rng.randrange(1000)]) for i in h] for t in range(rng.randrange(15))]
        s=[[(m,rng.choice(ws)) for m,ws in row] for row in sketch(x,h)]
        v=tuple(sum(row[i] for row in x) for i in range(n))
        check(s,h,[v],False)
    print('2000 random cases passed')

def failures():
    h=(0,0,1)
    for x in [((4,0,3),(0,4,3)),((10,0,4),(-20,1,4))]:
        s=[[(m,ws[0]) for m,ws in row] for row in sketch(x,h)]
        l,u=endpoints(s,h)
        v=list(map(sum,zip(*x)))
        assert v.index(max(v))==2 and u[2]<max(u)
        if min(map(min,x))<0: assert u[2]<max(l)
    l,u=endpoints([[(1,0),(3,2)]],h)
    ascending=sorted([l[0],l[2]])[1]
    assert top([1,0,3],2,range(3))=={0,2} and u[0]<ascending
    # deterministic first winner at max 1: earlier loser cannot even tie
    assert {r for r in it.product(range(2),repeat=2) if max(r)==1 and r.index(1)==0}=={(1,0),(1,1)}
    assert {r for r in it.product(range(2),repeat=2) if max(r)==1 and r.index(1)==1}=={(0,1)}
    print('counterexamples passed')

if __name__=='__main__':
    failures()
    for args in [(3,0,3,2),(3,2,3,2),(4,2,2,2),(3,3,2,2)]: exhaustive(*args)
    random_tests()
