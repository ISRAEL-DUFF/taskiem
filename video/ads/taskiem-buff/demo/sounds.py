"""trace-*.json → figures/sounds.json: when the film's phones are pressed and typed on"""
import json,glob
from pathlib import Path
D=Path(__file__).parents[1]/'figures'; TAPS=json.loads((D/'taps.json').read_text()); CUES=json.loads((D/'cues.json').read_text()); out={}
HEAR={'found','added','covered','plans','booked','given','said','sent','asked','asks','back','paid','locked','order','picked','signed','taken'}
for f in sorted(glob.glob('trace-*.json')):
    for sid,L in json.load(open(f)).items():
        r=[]; pl=list({x[1]:x for x in L if x[0]=='play'}.values())
        for (_,t0,n0,f0),(_,t1,n1,f1) in zip(pl,pl[1:]):
            if n0!=n1 or t1-t0>.15 or f1<=f0: continue
            at=lambda q:round(t0+(q-f0)/(f1-f0)*(t1-t0),2)
            for p in TAPS[n0]:
                if f0<=p[0]<f1: r.append([at(p[0]),'tap'])
            for c,q in CUES[n0].items():
                if c in HEAR and f0<=q<f1 and q>0: r.append([at(q),'recv' if c!='paid' else 'paid'])
                if c=='type' and 'send' in CUES[n0]:
                    a,b=q+.15,CUES[n0]['send']-.2
                    for i in range(int((b-a)/.14)):
                        k=a+(i+.5)*.14
                        if f0<=k<f1: r.append([at(k),'key'])
        for x in {round(x[2],2) for x in L if x[0]=='shut'}:
            r.append([x,'shut'])
        out[sid]=sorted(r)
(D/'sounds.json').write_text(json.dumps(out)); [print(k,[x for x in v if x[1]!='key'],sum(x[1]=='key' for x in v)) for k,v in out.items()]
