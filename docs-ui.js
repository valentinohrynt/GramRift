
(() => {
 const reduced=matchMedia('(prefers-reduced-motion: reduce)').matches;
 if(!reduced && 'IntersectionObserver' in window){
   const items=[...document.querySelectorAll('[data-reveal]')];
   const observer=new IntersectionObserver(entries=>{for(const e of entries){if(e.isIntersecting){e.target.classList.add('in-view');observer.unobserve(e.target)}}},{threshold:.13});
   document.documentElement.classList.add('reveal-ready');items.forEach(e=>observer.observe(e));
 }
 const nav=document.querySelector('.manual-nav');
 if(nav){
   const search=document.getElementById('docs-search');
   const groups=[...nav.querySelectorAll('details')];
   if(search) search.addEventListener('input',()=>{const q=search.value.trim().toLowerCase();for(const group of groups){const matches=group.textContent.toLowerCase().includes(q);group.hidden=!matches;if(q&&matches)group.open=true;}});
   const links=[...nav.querySelectorAll('a[href^="#"]')];
   const byId=new Map(links.map(a=>[a.hash.slice(1),a]));
   let active=null;
   function mark(id){const a=byId.get(id);if(!a||a===active)return;if(active){active.removeAttribute('aria-current');active.closest('details')?.removeAttribute('data-active')}active=a;a.setAttribute('aria-current','location');const group=a.closest('details');if(group){group.open=true;group.setAttribute('data-active','')}}
   function update(){let id='';for(const el of document.querySelectorAll('article section[id],article h2[id],article h3[id]')){if(el.getBoundingClientRect().top<=160)id=el.id;else break}if(id)mark(id)}
   let queued=false;addEventListener('scroll',()=>{if(!queued){queued=true;requestAnimationFrame(()=>{queued=false;update()})}},{passive:true});update();
   addEventListener('hashchange',()=>mark(location.hash.slice(1)));if(location.hash)mark(location.hash.slice(1));
 }
 for(const pre of document.querySelectorAll('article pre')){
   const wrapper=document.createElement('div');wrapper.className='code-wrap';pre.before(wrapper);wrapper.append(pre);
   const button=document.createElement('button');button.type='button';button.className='copy-code';button.textContent='Copy';button.setAttribute('aria-label','Copy code');wrapper.append(button);
   button.addEventListener('click',async()=>{try{await navigator.clipboard.writeText(pre.innerText);button.textContent='Copied';setTimeout(()=>button.textContent='Copy',1400)}catch{button.textContent='Select code';const range=document.createRange();range.selectNodeContents(pre);getSelection()?.removeAllRanges();getSelection()?.addRange(range)}});
 }
})();
