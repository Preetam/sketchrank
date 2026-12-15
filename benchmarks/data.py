import numpy as np,subprocess,concurrent.futures,io,hashlib
def get(pair):
 g,i=pair
 url=f'https://raw.githubusercontent.com/NetManAIOps/OmniAnomaly/master/ServerMachineDataset/train/machine-{g}-{i}.txt'
 b=subprocess.check_output(['curl','--retry','2','-fsSL',url])
 a=np.loadtxt(io.BytesIO(b),delimiter=',',max_rows=512)
 assert a.shape==(512,38) and a.min()>=0 and a.max()<=1
 return a.T,hashlib.sha256(b).hexdigest()+' '+url
with concurrent.futures.ThreadPoolExecutor(5) as pool:
 a,refs=zip(*pool.map(get,[(g,i) for g,n in enumerate([8,9,11],1) for i in range(1,n+1)]))
np.rint(np.vstack(a)*10000).astype('<u4').tofile('smd.bin')
open('sources.txt','w').write('\n'.join(refs)+'\n')
