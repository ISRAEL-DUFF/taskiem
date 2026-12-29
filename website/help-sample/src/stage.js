import * as T from 'three';
export function stage(canvas,files,opt){
 const r=new T.WebGLRenderer({canvas,antialias:true,alpha:true,powerPreference:'high-performance'});
 r.outputColorSpace=T.SRGBColorSpace;r.toneMapping=T.ACESFilmicToneMapping;r.toneMappingExposure=1.05;
 const sc=new T.Scene(),cam=new T.PerspectiveCamera(26,1,.1,60);
 // the light: soft boxes, seen only in the metal and the glass
 const es=new T.Scene();es.background=new T.Color(0x0a1410);
 const box=(x,y,z,w,h,c,k)=>{const m=new T.Mesh(new T.PlaneGeometry(w,h),new T.MeshBasicMaterial({color:new T.Color(c).multiplyScalar(k),side:T.DoubleSide}));m.position.set(x,y,z);m.lookAt(0,0,0);es.add(m)};
 box(-6,3,4,2.2,9,0xffffff,9);box(7,2,1,1.4,9,0xe9ffe0,10);box(0,8,0,8,3,0xffffff,5);box(3,-6,5,9,2,0xbfe8d2,1.6);box(-3,1,-7,3,8,0xdff5c0,4);box(-9,0,0,6,8,0xffffff,2.2);box(9,0,-1,6,8,0xffffff,2.2);
 const pm=new T.PMREMGenerator(r);sc.environment=pm.fromScene(es,.03).texture;
 const W=1,H=2.105,R=.163;
 const rr=(w,h,q)=>{const s=new T.Shape(),x=-w/2,y=-h/2;s.moveTo(x+q,y);s.lineTo(x+w-q,y);s.absarc(x+w-q,y+q,q,-Math.PI/2,0);s.lineTo(x+w,y+h-q);s.absarc(x+w-q,y+h-q,q,0,Math.PI/2);s.lineTo(x+q,y+h);s.absarc(x+q,y+h-q,q,Math.PI/2,Math.PI);s.lineTo(x,y+q);s.absarc(x+q,y+q,q,Math.PI,Math.PI*1.5);return s};
 const bodyG=new T.ExtrudeGeometry(rr(W-.03,H-.03,R-.015),{depth:.07,bevelEnabled:true,bevelThickness:.017,bevelSize:.015,bevelSegments:6,curveSegments:28});bodyG.translate(0,0,-.052);
 const glassG=new T.ShapeGeometry(rr(W-.024,H-.024,R-.012),28);
 const sw=W-.068,sh=sw*844/390,scrG=new T.ShapeGeometry(rr(sw,sh,R-.034),28);
 {const p=scrG.attributes.position,u=scrG.attributes.uv;for(let i=0;i<p.count;i++)u.setXY(i,p.getX(i)/sw+.5,p.getY(i)/sh+.5)}
 const btn=(y,h)=>{const g=new T.BoxGeometry(.012,h,.028);return[g,y]};
 const ld=new T.TextureLoader(),phones=files.map((f,i)=>{
  const g=new T.Group(),mats=[];const M=(m)=>{m.transparent=true;mats.push(m);return m};
  const metal=M(new T.MeshStandardMaterial({color:0xc3ccc6,metalness:1,roughness:.3}));
  g.add(new T.Mesh(bodyG,metal));
  for(const [x,y,h] of [[-.505,.52,.1],[-.505,.33,.17],[-.505,.12,.17],[.505,.28,.27]]){const b=new T.Mesh(new T.BoxGeometry(.012,h,.026),metal);b.position.set(x,y,-.016);g.add(b)}
  const gl=new T.Mesh(glassG,M(new T.MeshBasicMaterial({color:0x020403,toneMapped:false})));gl.position.z=.0372;g.add(gl);
  const sm=M(new T.MeshBasicMaterial({color:0x0d3b2e,toneMapped:false}));const s=new T.Mesh(scrG,sm);s.position.z=.0384;g.add(s);
  const sheen=new T.Mesh(glassG,new T.MeshStandardMaterial({color:0x000000,metalness:0,roughness:.12,transparent:true,blending:T.AdditiveBlending,depthWrite:false,envMap:sc.environment,envMapIntensity:.16}));sheen.position.z=.0396;g.add(sheen);
  g.userData={mats,sm,sheen:sheen.material,on:0};
  const load=()=>ld.load(f,t=>{t.colorSpace=T.SRGBColorSpace;t.anisotropy=r.capabilities.getMaxAnisotropy();t.generateMipmaps=true;t.minFilter=T.LinearMipmapLinearFilter;sm.map=t;g.userData.on=1;sm.needsUpdate=true;dirty=1;opt.ready&&opt.ready(i)});
  setTimeout(load,i<2||i>files.length-2?0:350);
  sc.add(g);return g});
 let sp=0,last=0,dirty=1,w=0,h=0,pos=0,hero=1,mx=0,my=0,tx=0,ty=0,seen=true,raf=0,t0=performance.now();
 const N=files.length,still=opt.still;
 const size=()=>{const b=canvas.getBoundingClientRect();if(!b.width)return;w=b.width;h=b.height;r.setPixelRatio(Math.min(devicePixelRatio||1,2));r.setSize(w,h,false);cam.aspect=w/h;cam.updateProjectionMatrix();dirty=1};
 new ResizeObserver(size).observe(canvas);size();
 const mix=(a,b,t)=>a+(b-a)*t,ss=(a,b,x)=>{x=Math.min(1,Math.max(0,(x-a)/(b-a)));return x*x*(3-2*x)};
 function frame(now){raf=0;if(!seen)return;
  const dt=Math.min(.1,(now-(last||now-16))/1000);last=now;const f=k=>1-Math.exp(-dt*k),target=opt.at(); // 0 = the opening, 1..N the chapters
  pos=still?Math.round(target):pos+(target-pos)*f(9);if(Math.abs(target-pos)<.0004)pos=target;
  mx+=(tx-mx)*f(3);my+=(ty-my)*f(3);
  const wide=w>900&&w/h>1.05,e=ss(0,1,pos),ch=Math.max(0,pos-1);const sT=opt.spin();sp+=(sT-sp)*(still?1:f(3.6));let q=((sp%N)+N)%N;if(q>N/2&&sT===Math.round(sT)&&e>0)q-=N;const k=e>0?q*(1-e)+ch:sp;const s=still?0:(now-t0)/1000;
  // the camera
  cam.position.set(0,0,wide?mix(6.35,5.55,e):mix(8.3,6.9,e));cam.lookAt(0,0,0);
  const vh=2*Math.tan(cam.fov*Math.PI/360)*cam.position.z,vw=vh*cam.aspect;
  const gx=wide?mix(0,vw*.21,Math.min(1,e*2.2)):0,gy=wide?mix(-vh*.45,-vh*.015,e):mix(-vh*.36,vh*.155,e),gs=wide?1:mix(1,Math.min(1,vh*.475/H),e);
  phones.forEach((g,i)=>{let d=((i-k)%N+N*1.5)%N-N/2;const a=Math.abs(d),sg=Math.sign(d)||1;
   const hx=sg*(1-Math.pow(1-Math.min(a,3)/3,1.35))*3.35,cy=-sg*Math.pow(Math.min(a,1.3),1.25)*vh*1.14;
   g.position.set(gx+hx*(1-e)*(1+e*1.5),gy+mix(-a*.02,cy,e)+Math.sin(s*.7+i*1.9)*.018,mix(-a*.8,-Math.min(a,1)*.7,e));
   g.rotation.set(mix(-.1,.03,e)-my*.05,mix(-d*.24,-.34+d*1.15,e)+mx*.11,mix(-d*.012,.035*(wide?1:.4),e));
   g.scale.setScalar(gs);
   const al=mix(1-ss(2.3,2.95,a),1-ss(.9,1.05,a),Math.min(1,e*2.2)),dim=mix(1-Math.min(a,3)*.23,1,e);
   g.visible=al>.004;for(const m of g.userData.mats)m.opacity=al;g.userData.sheen.opacity=al;
   g.userData.sm.color.setScalar(g.userData.on?dim:.012);g.userData.mats[0].color.setHex(0xc3ccc6).multiplyScalar(dim);g.renderOrder=-a});
  r.render(sc,cam);if(!still||dirty||pos!==target){dirty=0;go()}}
 const go=()=>{if(!raf&&seen)raf=requestAnimationFrame(frame)};
 new IntersectionObserver(x=>{seen=x[0].isIntersecting;go()}).observe(canvas);
 addEventListener('scroll',go,{passive:true});
 if(!still&&matchMedia('(hover:hover)').matches)addEventListener('pointermove',e=>{tx=e.clientX/innerWidth*2-1;ty=e.clientY/innerHeight*2-1},{passive:true});
 go();return{go}}
