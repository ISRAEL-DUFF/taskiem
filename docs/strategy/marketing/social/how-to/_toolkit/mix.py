import numpy as np, wave, json, subprocess
sr=48000; T=70.0; N=int(T*sr)
def rd(f):
    w=wave.open(f);a=np.frombuffer(w.readframes(w.getnframes()),np.int16).astype(np.float32)/32768
    return a.reshape(-1,w.getnchannels())
L=json.load(open('lines.json'))
starts={'L1':0.4,'L2':4.2,'L3':8.7,'S1':12.3,'S2':20.2,'S3':26.6,'S4':34.7,'S5':42.8,'S6':50.5,'L10':60.5,'L11':65.3}
voice=np.zeros(N,np.float32); src={}
for k,s in starts.items():
    f,a,b=L[k]
    if f not in src: src[f]=rd(f)[:,0]
    seg=src[f][int(a*sr):int(b*sr)].copy(); fl=int(.03*sr)
    seg[:fl]*=np.linspace(0,1,fl); seg[-fl:]*=np.linspace(1,0,fl)
    i=int(s*sr); voice[i:i+len(seg)]+=seg
    print(k,'%.2f-%.2f'%(s,s+len(seg)/sr))
mus=rd('music.wav')[:N]; mus=np.pad(mus,((0,N-len(mus)),(0,0)))
env=(np.convolve(np.abs(voice),np.ones(2400)/2400,'same')>0.004).astype(np.float32)
k=int(.3*sr); env=np.convolve(env,np.ones(k)/k,'same')
g=1-0.5*env; fade=np.ones(N,np.float32); fl=int(1.0*sr); fade[-fl:]=np.linspace(1,0,fl)
fi=int(0.25*sr); fade[:fi]=np.linspace(0,1,fi)
out=mus*(0.33*g*fade)[:,None]+voice[:,None]
taps=[15.2,18.4,21.9,26.7,29.0,30.4,31.2,32.9,40.2,44.4,49.6,52.0,52.9,56.6]
sw=[8.1,11.85,20.0,26.4,34.5,42.6,50.3,60.0]
fx=[('tap',t,0.35) for t in taps]+[('swoosh',t,0.3) for t in sw]+[('chime',53.95,0.35),('chime',65.2,0.3)]
for name,t,v in fx:
    s=rd(f'sfx_{name}.wav')*v; i=int(t*sr); n=min(len(s),N-i); out[i:i+n]+=s[:n]
out=np.clip(out,-1,1)
w=wave.open('pre.wav','wb');w.setnchannels(2);w.setsampwidth(2);w.setframerate(sr);w.writeframes((out*32767).astype(np.int16).tobytes());w.close()
subprocess.run(['ffmpeg','-v','error','-y','-i','pre.wav','-af','loudnorm=I=-14:TP=-1.5:LRA=11','-ar','48000','mix.wav'],check=True)
