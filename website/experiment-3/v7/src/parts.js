// What the home page and the Schools page both have: the opening with its
// chapters, the chats, and the path the reader walks along.
const gl=document.documentElement.classList;
// C: picture, headline, title, words, what is in it, and the film to play in place of the picture
const opening=C=>{$('#ask').innerHTML=C.map((c,i)=>`<i${i?'':' class="on"'}>${c[1]}</i>`).join('');
$('#work').innerHTML=C.map(c=>`<section class="ch"><div><h2>${c[2]}</h2><p>${c[3]}</p><ul>${c[4].map(x=>`<li>${x}</li>`).join('')}</ul></div><img class="flat" src="${I+c[0]}.webp" alt="" loading="lazy"></section>`).join('');
let spin=0;const stage=$('#stage'),go=$('#go');$('#gl').addEventListener('webglcontextlost',lost);
try{TK.stage($('#gl'),{under:()=>go.offsetTop+go.offsetHeight,ready:()=>stage.classList.add('on'),list:C.map(c=>c[5]?{frames:c[5]}:{src:I+c[0]+'.webp'}),at:()=>Math.max(0,Math.min(C.length,scrollY/innerHeight)),spin:()=>spin,still})}catch(e){lost()}
if(!still)setInterval(()=>{if(document.hidden||scrollY>innerHeight*.35)return;const e=$$('#ask i'),a=spin%C.length;spin++;const b=spin%C.length;e.forEach((x,i)=>x.className=i===a?'off':i===b?'on':'')},3200);};
// K: name, icon, pictures, how long each stays, and what Taskiem did by which message; cp is the one in front at first
const talks=(K,cp)=>{let ct=null;const cn=$('#cn'),said=(i,n)=>{if(i===cp)$$('#cd li').forEach((e,k)=>e.classList.toggle('on',n>=K[i][4][k][1]))},
talk=(i,first)=>{cp=i;$('#chat').dataset.c=i;const w=$('#cw');if(first||still)w.textContent=K[i][0];else{w.className='out';setTimeout(()=>{w.textContent=K[i][0];w.className=''},260)}
$('#cd').innerHTML=K[i][4].map(x=>`<li><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M4 13l5.500 5.500L20 7"/></svg>${x[0]}</li>`).join('');$$('#cn button').forEach((b,k)=>{b.className=k===i?'on':'';b.setAttribute('aria-pressed',k===i)});$('#cf').src=`${I}c-${K[i][2]}${K[i][3].length-1}.webp`;if(still||gl.contains('nogl'))said(i,9);ct&&ct.go()};
cn.innerHTML=K.map((c,i)=>`<button data-i="${i}"><img src="${I}logos/${c[1]}.svg" alt="">${c[0]}</button>`).join('');talk(cp,1);
cn.onclick=e=>{const b=e.target.closest('button');if(b&&+b.dataset.i!==cp)talk(+b.dataset.i)};
near($('#chat'),()=>{if(gl.contains('nogl')){said(cp,9);return}try{ct=TK.chats($('#ct'),{list:K.map(c=>c[3].map((h,n)=>({src:`${I}c-${c[2]}${n}.webp`,how:'fade',hold:h}))),pick:()=>cp,tell:said,done:()=>talk((cp+1)%K.length),still})}catch(e){lost();said(cp,9)}},'700px');};
// SALE: picture, short name, title, words
const walks=SALE=>{const path=$('#path'),pn=$('#pn');path.style.height=still?'':SALE.length*78+60+'svh';
$('#ps').innerHTML=SALE.map(x=>`<div><h3>${x[2]}</h3><p>${x[3]}</p></div>`).join('');pn.innerHTML=SALE.map((x,i)=>`<button data-i="${i}" aria-label="${x[1]}">${x[1]}</button>`).join('');
let step=-1,picked=0;const far=()=>{if(still)return picked;const b=path.getBoundingClientRect();return Math.max(0,Math.min(1,-b.top/(b.height-innerHeight)))*(SALE.length-.4)},
walk=()=>{const f=far(),i=Math.min(SALE.length-1,Math.floor(f)),u=Math.min(1,Math.max(0,(f-i-.5)/.5));return Math.min(SALE.length-1,i+u*u*(3-2*u))},
mark=()=>{const i=Math.round(walk());if(i===step)return;step=i;$$('#ps div').forEach((e,k)=>{e.className=k===i?'on':k<i?'was':'';e.setAttribute('aria-hidden',k!==i)});$$('#pn button').forEach((e,k)=>{e.className=k===i?'on':k<i?'past':'';e.setAttribute('aria-current',k===i?'step':'false')});$('#pf').src=I+SALE[i][0]+'.webp'};
addEventListener('scroll',mark,{passive:true});mark();let pw;
pn.onclick=e=>{const b=e.target.closest('button');if(!b)return;const i=+b.dataset.i;if(still){picked=i;mark();pw&&pw.go();return}const r=path.getBoundingClientRect();scrollTo({top:scrollY+r.top+(i+.2)/(SALE.length-.4)*(r.height-innerHeight),behavior:'smooth'})};
near(path,()=>{if(gl.contains('nogl'))return;try{pw=TK.path($('#pt'),{list:SALE.map(x=>I+x[0]+'.webp'),at:walk,still})}catch(e){lost()}},'900px');};
