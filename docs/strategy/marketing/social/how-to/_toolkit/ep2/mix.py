import numpy as np, wave, json, subprocess
sr=48000; T=76.0; N=int(T*sr)
def rd(f):
    w=wave.open(f);a=np.frombuffer(w.readframes(w.getnframes()),np.int16).astype(np.float32)/32768
    return a.reshape(-1,w.getnchannels())
L=json.load(open('lines.json'))
starts={'P1':0.4,'P2':6.2,'T':10.2,'W1a':14.5,'W1b':21.3,'W1c':25.1,'W1d':28.6,'W2a':33.5,'W2b':39.9,'W2c':43.8,
        'W3a':48.8,'W3b':55.0,'W3c':60.5,'R':66.4,'E':71.4}
voice=np.zeros(N,np.float32); src=rd('vo.wav')[:,0]
for k,s in starts.items():
    f,a,b=L[k]; seg=src[int(a*sr):int(b*sr)].copy(); fl=int(.03*sr)
    seg[:fl]*=np.linspace(0,1,fl); seg[-fl:]*=np.linspace(1,0,fl)
    i=int(s*sr); voice[i:i+len(seg)]+=seg
mus=rd('music.wav')[:N]; mus=np.pad(mus,((0,N-len(mus)),(0,0)))
def movavg(x,k):
    c=np.cumsum(np.concatenate([[0.0],x.astype(np.float64)]))
    y=(c[k:]-c[:-k])/k
    pad=k//2
    return np.concatenate([np.full(pad,y[0]),y,np.full(len(x)-len(y)-pad,y[-1])]).astype(np.float32)
env=(movavg(np.abs(voice),2400)>0.004).astype(np.float32)
env=movavg(env,int(.3*sr))
g=1-0.5*env; fade=np.ones(N,np.float32); fl=int(1.5*sr); fade[-fl:]=np.linspace(1,0,fl)
fi=int(0.25*sr); fade[:fi]=np.linspace(0,1,fi)
out=mus*(0.33*g*fade)[:,None]+voice[:,None]
taps=[18.7,20.1,21.5,22.2,24.0,24.8,26.4,29.0,36.4,37.4,39.3,42.6,44.1,46.4,50.6,53.4,57.3,59.7,65.3]
sw=[9.6,13.9,33.3,48.6,66.0]
fx=[('tap',t,0.35) for t in taps]+[('swoosh',t,0.3) for t in sw]+[('chime',28.35,0.33),('chime',45.85,0.33),('chime',61.3,0.33),('chime',71.2,0.3)]
for name,t,v in fx:
    s=rd(f'sfx_{name}.wav')*v; i=int(t*sr); n=min(len(s),N-i); out[i:i+n]+=s[:n]
out=np.clip(out,-1,1)
w=wave.open('pre.wav','wb');w.setnchannels(2);w.setsampwidth(2);w.setframerate(sr);w.writeframes((out*32767).astype(np.int16).tobytes());w.close()
subprocess.run(['ffmpeg','-v','error','-y','-i','pre.wav','-af','loudnorm=I=-14:TP=-1.5:LRA=11','-ar','48000','mix.wav'],check=True)
