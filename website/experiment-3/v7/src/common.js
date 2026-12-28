// What both pages share: the bar that follows the ground under it, and the mark.
const lost=()=>{document.documentElement.classList.add('nogl');$('#stage')?.classList.remove('on')};
const near=(el,f,m)=>{const x=new IntersectionObserver(e=>{if(e[0].isIntersecting){x.disconnect();f()}},{rootMargin:m});x.observe(el)};
const bar=()=>{const d=$$('.stage,.chat,.path,.gate,.rest,.ph,.end').find(e=>{const b=e.getBoundingClientRect();return b.top<=50&&b.bottom>50});$('#top').className='top '+(d?d.matches('.path,.rest')?'deep':d.matches('.chat')?'lime':'':'solid');$('#top').style.setProperty('--sc',scrollY>60&&d?1:0)};
addEventListener('scroll',bar,{passive:true});bar();
near($('#mk'),()=>{try{TK.mark($('#mk'),{still})}catch(e){$('#mk').remove()}},'600px');
