'use strict';
const $=i=>document.getElementById(i),$$=(s,p=document)=>[...p.querySelectorAll(s)];
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
const ico=n=>`<svg aria-hidden="true"><use href="#i-${n}"/></svg>`,nf=n=>n.toLocaleString('id-ID');
const keep=(k,v)=>{try{if(v===undefined)return localStorage[k];localStorage[k]=v}catch{}};
const BL=['Jan','Feb','Mar','Apr','Mei','Jun','Jul','Agu','Sep','Okt','Nov','Des'],ARAH=['Masuk','Keluar','Internal'],PAGE=50;
const HEAD='  Date     Time    Ext CO        Dial Number        Ring Duration  Acc code  CD\n'+'-'.repeat(80)+'\n';
const ymd=d=>d.getFullYear()+'-'+String(d.getMonth()+1).padStart(2,'0')+'-'+String(d.getDate()).padStart(2,'0');
const ago=n=>{const d=new Date();d.setDate(d.getDate()-n);return ymd(d)};
const tgl=s=>s?`${+s.slice(8)} ${BL[+s.slice(5,7)-1]} ${s.slice(0,4)}`:'';
const dur=n=>n<0?'':n<3600?`${Math.floor(n/60)}:${String(n%60).padStart(2,'0')}`:`${Math.floor(n/3600)}:${String(Math.floor(n%3600/60)).padStart(2,'0')}:${String(n%60).padStart(2,'0')}`;
function lama(ms){const s=Math.max(0,Math.floor(ms/1000)),d=Math.floor(s/86400),h=Math.floor(s%86400/3600),m=Math.floor(s%3600/60);return d?`${d} hari ${h} jam`:h?`${h} jam ${m} menit`:m?`${m} menit`:`${s} detik`}
const S={from:ago(0),to:ago(0),rows:[],list:[],shown:0,view:keep('tampilan')=='raw'?'raw':'tbl',sort:'t',dir:-1,pg:1,per:keep('perHal')||'25',sel:new Set,fresh:new Set,table:false,ready:false};
let st=null,seq=-1,eseq=-1,quit=false,today=ago(0),loadId=0;

const get=async u=>{const r=await fetch(u);if(!r.ok)throw Error((await r.text()).trim());return r.json()};
const post=async(u,b)=>{const r=await fetch(u,{method:'POST',headers:{'X-SMDR':'1','Content-Type':'application/json'},body:JSON.stringify(b||{})});if(!r.ok)throw Error((await r.text()).trim())};
function toast(m,bad){const e=document.createElement('div');e.textContent=m;if(bad)e.className='bad';$('toasts').append(e);setTimeout(()=>e.remove(),3200)}
const act=f=>async e=>{try{await f(e)}catch(x){toast(x.message,true)}};
const ask=(t,p,ok)=>new Promise(res=>{const d=$('ask');d.querySelector('h2').textContent=t;d.querySelector('p').textContent=p;const[a,b]=$$('button',d);b.textContent=ok;let v=false;a.onclick=()=>d.close();b.onclick=()=>{v=true;d.close()};d.onclose=()=>res(v);d.showModal()});

/* Navigasi dan tema */
function route(){const p=['dasbor','log','pabx','koneksi','pengaturan'].find(x=>x==location.hash.slice(1))||'dasbor';S.page=p;$$('.page').forEach(e=>e.hidden=e.id!='p-'+p);$$('nav a').forEach(a=>{const on=a.hash=='#'+p;a.classList.toggle('on',on);on?a.setAttribute('aria-current','page'):a.removeAttribute('aria-current')});
document.body.classList.remove('nav');const slot=document.querySelector(`#p-${p} .rangeSlot`);if(slot)slot.append($('range'));scrollTo(0,0);if(p=='pengaturan')act(settings)();draw()}
addEventListener('hashchange',route);$$('nav a').forEach(a=>a.setAttribute('aria-label',a.textContent.trim()));
function mini(on){document.documentElement.classList.toggle('mini',on);keep('menu',on?'kecil':'');const t=on?'Lebarkan menu':'Kecilkan menu';$('mini').title=t;$('mini').setAttribute('aria-label',t);$('mini').setAttribute('aria-expanded',!on)}
$('mini').onclick=()=>mini(!document.documentElement.classList.contains('mini'));mini(keep('menu')=='kecil');$('openNav').onclick=()=>{document.body.classList.add('nav');$('closeNav').focus()};$('closeNav').onclick=$('shade').onclick=()=>document.body.classList.remove('nav');
function theme(t){if(t)document.documentElement.dataset.theme=t;else delete document.documentElement.dataset.theme;keep('tema',t);$$('#theme button').forEach(b=>{const on=b.dataset.t==t;b.classList.toggle('on',on);b.setAttribute('aria-pressed',on)})}
$$('#theme button').forEach(b=>b.onclick=()=>theme(b.dataset.t));theme(document.documentElement.dataset.theme||'');

/* Status koneksi */
const T={off:'Tidak terhubung',connecting:'Menghubungi PABX',login:'Login ke PABX',online:'Terhubung',waiting:'Menyambung ulang',denied:'Login ditolak'};
function paint(){const n=st.now,d=[];let t=T[st.state],det;
if(st.state=='online')d.push('Sudah '+lama(n-st.since),st.lastData?'data terakhir '+lama(n-st.lastData)+' lalu':'belum ada data masuk');
else if(st.state=='off')d.push('Log tidak direkam selama tidak terhubung');
else{if(st.message)d.push(st.message);if(st.retryAt)d.push('mencoba lagi dalam '+Math.max(0,Math.ceil((st.retryAt-n)/1000))+' detik')}
if(st.drops)d.push(`terputus ${st.drops} kali sejak aplikasi dibuka`);
$('pill').className=$('conn').className=st.state;$('conn').classList.add('card','conn');$('pillt').textContent=t;$('ct').textContent=t;$('cd').textContent=d.join(' · ');
$('cb').textContent=st.state=='off'?'Hubungkan':'Putuskan';$('cb').className='btn '+(st.state=='off'?'p':'d');document.title=(st.state=='online'?'● ':'○ ')+t+' - SMDR Monitor';
$('alert').hidden=!st.diskError;$('alert').textContent=st.diskError;if(st.state!=liveNow){liveNow=st.state;$$('.live').forEach(e=>{e.className=liveCls(e.classList.contains('solo'));(e.tagName=='TR'?e.cells[0]:e).innerHTML=liveTx()});cond()}}
$('cb').onclick=act(async()=>{if(st&&st.state!='off'){if(await ask('Putuskan koneksi?','Log berhenti direkam sampai Anda menghubungkannya lagi.','Putuskan'))await post('/api/disconnect')}else await post('/api/connect')});

/* Penanda tempat log baru akan muncul */
let liveNow='';const DOTS='<span class="dots" aria-hidden="true"><i></i><i></i><i></i></span>';
const liveTx=()=>liveNow=='online'?'Menunggu log baru'+DOTS:['connecting','login','waiting'].includes(liveNow)?'Menyambung ke PABX'+DOTS:liveNow?'Perekaman berhenti, PABX tidak terhubung':'Memuat'+DOTS;
const liveCls=solo=>'live '+(solo?'solo ':'')+liveNow,liveOn=()=>S.to>=today,liveRow=n=>liveOn()?`<tr class="${liveCls()}"><td colspan="${n}">${liveTx()}</td></tr>`:'';

/* Tabel dengan pencarian, filter, urutan, dan halaman */
const PER=['10','25','50','100','all'];
function pagerHTML(pg,per,n){const last=per=='all'?1:Math.max(1,Math.ceil(n/per)),a=n?per=='all'?1:(pg-1)*per+1:0,b=per=='all'?n:Math.min(n,pg*per);const P=new Set([1,last,pg-1,pg,pg+1].filter(x=>x>0&&x<=last));let o='',prev=0;
[...P].sort((x,y)=>x-y).forEach(x=>{if(x-prev>1)o+='<span class="far">…</span>';o+=`<button type="button" data-p="${x}"${x==pg?' aria-current="page"':Math.abs(x-pg)>1?' class="far"':''} aria-label="Halaman ${x}">${nf(x)}</button>`;prev=x});
return`<span>${n?`${nf(a)}–${nf(b)} dari ${nf(n)}`:'0 baris'}</span><label>Per halaman<select data-per>${[...new Set([...PER,String(per)])].sort((x,y)=>(+x||1e9)-(+y||1e9)).map(x=>`<option value="${x}"${x==per?' selected':''}>${x=='all'?'Semua':x}</option>`).join('')}</select></label>${last>1?`<div class="pages"><button type="button" data-p="${pg-1}"${pg<2?' disabled':''} aria-label="Sebelumnya">‹</button>${o}<button type="button" data-p="${pg+1}"${pg>=last?' disabled':''} aria-label="Berikutnya">›</button></div>`:''}`}
const cmp=(a,b,k)=>{const x=a[k]??'',y=b[k]??'';return typeof x=='number'&&typeof y=='number'?x-y:String(x).localeCompare(String(y),'id',{numeric:true})};
function DT(el,o){let rows=[],list=[],pg=1,per=String(o.per||10),sk=o.sort[0],sd=o.sort[1],q='';const f={};
el.classList.add('dt');if(!o.row)el.classList.add('stack');
el.innerHTML=`<div class="tb"><label class="search">${ico('search')}<input type="search" placeholder="${o.ph||'Cari'}" aria-label="${o.ph||'Cari'}" autocomplete="off"></label><span class="sp"></span>${(o.filters||[]).map(x=>`<select data-f="${x[0]}" aria-label="${x[1]}"></select>`).join('')}</div><div class="tw"><table class="${o.row?'calls':''}"></table></div><div class="empty" hidden><b></b><p></p></div><div class="pager"></div>`;
const T=el.querySelector('table'),E=el.querySelector('.empty'),P=el.querySelector('.pager'),live=()=>o.live&&sk=='t'&&(sd<0?pg==1:per=='all'||pg*per>=list.length);
const cell=(c,r)=>`<td data-l="${c.n}" class="${c.num?'num ':''}${c.cls||''}">${c.html?c.html(r):esc(r[c.k]??'')}</td>`;
function out(){list=rows.filter(r=>Object.keys(f).every(k=>!f[k]||String(r[k])==f[k])&&(!q||o.text(r).toLowerCase().includes(q))).sort((a,b)=>cmp(a,b,sk)*sd||(a.i-b.i)*sd||0);const last=per=='all'?1:Math.max(1,Math.ceil(list.length/per));pg=Math.min(Math.max(1,pg),last);
const v=per=='all'?list:list.slice((pg-1)*per,pg*per),L=live()?liveRow(o.cols.length):'';T.innerHTML='<thead><tr>'+o.cols.map(c=>`<th class="${c.num?'num ':''}${c.hm?'h-m':''}" aria-sort="${sk==c.k?(sd>0?'ascending':'descending'):'none'}"><button type="button" data-s="${c.k}">${c.n}</button></th>`).join('')+'</tr></thead><tbody>'+(sd<0?L:'')+v.map((r,i)=>o.row?o.row(r):`<tr data-r="${(per=='all'?0:(pg-1)*per)+i}"${o.on?' tabindex="0"':' style="cursor:default"'}>${o.cols.map(c=>cell(c,r)).join('')}</tr>`).join('')+(sd<0?'':L)+'</tbody>';
T.parentNode.hidden=!v.length&&!L;E.hidden=v.length>0;E.children[0].textContent=rows.length?'Tidak ada yang cocok':o.empty||'Belum ada data';E.children[1].textContent=rows.length?'Ubah kata pencarian atau filter.':o.emptyP||'';P.innerHTML=pagerHTML(pg,per,list.length)}
el.querySelector('input').oninput=e=>{q=e.target.value.trim().toLowerCase();pg=1;out()};$$('[data-f]',el).forEach(s=>s.onchange=()=>{f[s.dataset.f]=s.value;pg=1;out()});
P.onclick=e=>{const b=e.target.closest('[data-p]');if(b&&!b.disabled){pg=+b.dataset.p;out()}};P.onchange=e=>{per=e.target.value;pg=1;out()};
T.onclick=e=>{const s=e.target.closest('[data-s]');if(s){sd=sk==s.dataset.s?-sd:s.dataset.s=='t'?-1:1;sk=s.dataset.s;pg=1;out();T.querySelector(`[data-s="${sk}"]`).focus();return}const t=e.target.closest('tr');if(!t||!o.on)return;if(t.dataset.r)o.on(list[t.dataset.r]);else if(t.dataset.i)o.on(S.rows[t.dataset.i])};
T.onkeydown=e=>{if(e.key=='Enter'&&e.target.tagName=='TR')e.target.click()};
return{set(r){rows=r;r.forEach((x,i)=>{if(x.i===undefined)x.i=i});(o.filters||[]).forEach(([k,n])=>{const s=el.querySelector(`[data-f="${k}"]`),v=[...new Set(r.map(x=>x[k]).filter(Boolean).map(String))];if(f[k]&&!v.includes(f[k]))v.push(f[k]);s.innerHTML=`<option value="">${n}: semua</option>`+v.sort((a,b)=>a.localeCompare(b,'id',{numeric:true})).map(x=>`<option${x==f[k]?' selected':''}>${esc(x)}</option>`).join('')});out()}}}

/* Data */
async function load(live){const id=++loadId;if(!live){S.sel.clear();S.fresh.clear();S.pg=1;skeleton()}
const a=await get(`/api/log?from=${S.from}&to=${S.to}`);if(id!=loadId)return;const old=live?new Set(S.rows.map(r=>r.k)):null,c={};
a.forEach((r,i)=>{const n=c[r.date]=(c[r.date]||0)+1;r.k=r.date+'|'+n;r.i=i;r.t=r.date+r.time;if(old&&!old.has(r.k))S.fresh.add(r.k)});
S.rows=a;S.ready=true;options();if(live&&old.size&&S.fresh.size&&S.page!='log')toast('Data panggilan baru masuk');draw();setTimeout(()=>S.fresh.clear(),3500)}
function options(){const fill=(e,v)=>{const now=e.value;if(now&&!v.includes(now))v.push(now);e.innerHTML='<option value="">Semua</option>'+v.sort().map(x=>`<option>${esc(x)}</option>`).join('');e.value=now};
fill($('fExt'),[...new Set(S.rows.map(r=>r.ext).filter(Boolean))]);fill($('fCat'),[...new Set(S.rows.map(r=>r.cat).filter(Boolean))])}
const rtext=()=>S.from==S.to?(S.from==today?'hari ini, ':'')+tgl(S.from):tgl(S.from)+' sampai '+tgl(S.to);
function skeleton(){const row=n=>`<tr>${`<td><span class="sk" style="width:80%;min-width:70px"></span></td>`.repeat(n)}</tr>`;
$('tbl').innerHTML='<tbody>'+row(7).repeat(9)+'</tbody>';$('raw').innerHTML='<span class="sk" style="width:55%;margin:9px 0"></span>'.repeat(10);
$('stats').innerHTML='<div class="card stat"><span class="sk" style="width:50%"></span><b><span class="sk" style="width:35%;height:26px"></span></b></div>'.repeat(4);$('chart').innerHTML='<span class="sk" style="height:200px"></span>';$('topx').innerHTML='<span class="sk" style="margin:16px 0"></span>'.repeat(6);$('empty').hidden=true;$('sent').innerHTML='';$('pager').textContent='Memuat data';$('liveE').hidden=true}

const F=[['fType','type'],['fStatus','status'],['fCat','cat'],['fExt','ext']];
function filtered(){const q=$('q').value.trim().toLowerCase(),f=F.map(([i,k])=>[$(i).value,k]).filter(x=>x[0]);
return S.rows.filter(r=>f.every(([v,k])=>r[k]==v)&&(!q||(r.raw+' '+r.status+' '+r.cat+' '+r.type).toLowerCase().includes(q)))}
function draw(){if(!S.ready)return;$$('.rangeText').forEach(e=>e.textContent=rtext());if(S.page=='dasbor')dash();if(S.page=='log')log();if(S.page=='pabx')pabx();if(S.page=='koneksi')tEv.set(S.events||[])}

/* Tabel terstruktur */
const COL=[['t','Waktu'],['type','Arah'],['ext','Ekstensi'],['co','CO'],['num','Nomor'],['ring','Dering',1],['dur','Durasi',1],['status','Status']];
const no=r=>r.type=='Alarm'?`#${esc(r.code)} ${esc(r.name)}<small>Alarm ${esc(r.level)}</small>`:r.type=='Lain'?esc(r.raw):r.type=='Internal'?'EXT '+esc(r.num):(r.num?esc(r.num):'<span class="muted">Tidak tercatat</span>')+(r.name||r.cat||!r.num?`<small>${esc(r.name||r.cat||'Ditutup sebelum nomor terbaca')}</small>`:'');
const bad=r=>r.status=='Tak terjawab'?`<span class="badge m">${ico('miss')}Tak terjawab</span>`:r.status=='Transfer'?`<span class="badge t">${ico('swap')}Transfer</span>`:r.type=='Alarm'?'<span class="badge a">Alarm PABX</span>':'';
const row=(r,ck,d=0)=>`<tr tabindex="0" data-i="${r.i}" class="in${S.fresh.has(r.k)?' new':''}${S.sel.has(r.k)?' sel':''}" style="animation-delay:${d}ms">${ck?`<td class="ck"><input type="checkbox" aria-label="Pilih baris"${S.sel.has(r.k)?' checked':''}></td>`:''}<td class="wk">${tgl(r.date)}<small>${r.time}</small></td><td class="di"><span class="dir"><i class="sw3 ${r.type}"></i>${r.type}</span></td><td class="ex">${r.ext?`<b>${esc(r.ext)}</b>`:''}</td><td class="h-m">${esc(r.co)||'–'}</td><td class="no" title="${esc(r.num)}">${no(r)}</td><td class="num h-m">${r.ring<0?'–':r.ring+' dtk'}</td><td class="num du">${r.dur<0?'':dur(r.dur)}</td><td class="st">${bad(r)}</td></tr>`;
const head=()=>`<thead><tr>${1?`<th style="width:44px"><input type="checkbox" id="all" aria-label="Pilih semua hasil"></th>`:''}${COL.map(([k,n,r])=>`<th class="${r?'num':''}${k=='co'||k=='ring'?' h-m':''}" aria-sort="${S.sort==k?(S.dir>0?'ascending':'descending'):'none'}"><button data-s="${k}">${n}</button></th>`).join('')}</tr></thead>`;
function log(){const L=filtered(),q=$('q').value.trim(),raw=S.view=='raw';S.chrono=L;const k=S.sort;
S.list=[...L].sort((a,b)=>{const x=a[k],y=b[k];return (typeof x=='number'?x-y:String(x).localeCompare(String(y),'id',{numeric:true}))*S.dir||(k=='t'?(a.i-b.i)*S.dir:b.i-a.i)});
$$('#view button').forEach(b=>{const on=b.dataset.v==S.view;b.classList.toggle('on',on);b.setAttribute('aria-pressed',on)});
const on=F.filter(([i])=>$(i).value);$('fn').hidden=!on.length;$('fn').textContent=on.length;$('chips').hidden=!on.length&&!q;
$('chips').innerHTML=on.map(([i])=>`<button data-c="${i}" aria-label="Hapus filter ${esc($(i).value)}">${esc(i=='fExt'?'Ekstensi '+$(i).value:$(i).value)} ✕</button>`).join('')+(q?`<button data-c="q">Cari: ${esc(q)} ✕</button>`:'')+'<button class="lnk" data-c="*">Hapus semua</button>';
const any=L.length>0,lv=liveOn();$('liveE').hidden=any||!lv;$('liveE').className=liveCls(1);$('liveE').innerHTML=liveTx();$('tw').hidden=raw||!any;$('rawWrap').hidden=!raw||!any;$('empty').hidden=any;$('sent').hidden=raw||!any;
if(!any){const[b,p]=[$('empty').querySelector('b'),$('empty').querySelector('p')];b.textContent=S.rows.length?'Tidak ada panggilan yang cocok':'Belum ada log pada tanggal ini';p.textContent=S.rows.length?'Ubah kata pencarian atau hapus filter.':'Data muncul otomatis setelah PABX mengirimnya.'}
if(raw&&any){const p=$('raw'),end=!p.dataset.ok||p.scrollHeight-p.scrollTop-p.clientHeight<50;const hl=t=>{let s=esc(t);if(!q)return s;const i=t.toLowerCase().indexOf(q.toLowerCase());return i<0?s:esc(t.slice(0,i))+'<mark>'+esc(t.slice(i,i+q.length))+'</mark>'+esc(t.slice(i+q.length))};
p.innerHTML=`<span class="hd">${HEAD}</span>`+L.map(r=>r.type=='Alarm'?`<span class="al">${hl(r.raw)}</span>`:hl(r.raw)).join('\n')+(lv?`\n<span class="${liveCls()}">${liveTx()}</span>`:'');p.dataset.ok=1;if(end)p.scrollTop=p.scrollHeight}
if(!raw&&any){const all=S.per=='all',last=all?1:Math.ceil(S.list.length/S.per);S.pg=Math.min(Math.max(1,S.pg),last);let v;if(all){S.shown=Math.min(Math.max(S.shown,PAGE),S.list.length);v=S.list.slice(0,S.shown)}else{v=S.list.slice((S.pg-1)*S.per,S.pg*S.per);S.shown=S.list.length}
const asc=k=='t'&&S.dir>0,L2=lv&&(asc?S.pg==last&&S.shown>=S.list.length:S.pg==1)?liveRow(9):'';$('tbl').innerHTML=head()+'<tbody>'+(asc?'':L2)+v.map(r=>row(r,1)).join('')+(asc?L2:'')+'</tbody>'}
foot();selbar()}
function foot(){const n=S.chrono.length,raw=S.view=='raw';$('pager').innerHTML=raw?nf(n)+' baris':pagerHTML(S.pg,S.per,n);const m=!raw&&S.per=='all'&&S.shown<n;if(m)$('pager').firstChild.textContent=`${nf(S.shown)} dari ${nf(n)} dimuat, gulir untuk lanjut`;$('sent').innerHTML=m?'<span class="sk"></span><span class="sk"></span>':''}
$('pager').onclick=e=>{const b=e.target.closest('[data-p]');if(b&&!b.disabled){S.pg=+b.dataset.p;log();$('tbl').scrollIntoView({block:'nearest'});if($('tbl').getBoundingClientRect().top<64)scrollBy(0,$('tbl').getBoundingClientRect().top-80)}};$('pager').onchange=e=>{S.per=e.target.value;keep('perHal',S.per);S.pg=1;S.shown=0;log();more()};
let busy=false;function more(){if(busy||S.page!='log'||S.view=='raw'||S.per!='all'||!S.ready||S.shown>=S.list.length)return;if($('sent').getBoundingClientRect().top>innerHeight+250)return;busy=true;const L=S.list;
setTimeout(()=>{busy=false;if(L!=S.list)return more();const a=L.slice(S.shown,S.shown+PAGE);$('tbl').tBodies[0].insertAdjacentHTML('beforeend',a.map((r,i)=>row(r,1,Math.min(i,12)*18)).join(''));S.shown+=a.length;foot();more()},160)}
new IntersectionObserver(e=>e[0].isIntersecting&&more(),{rootMargin:'250px'}).observe($('sent'));addEventListener('scroll',more,{passive:true});
const reset=()=>{S.shown=0;S.pg=1;S.sel.clear();log();more()};
$('tbl').onclick=e=>{const s=e.target.closest('[data-s]');if(s){const k=s.dataset.s;S.dir=S.sort==k?-S.dir:k=='t'?-1:1;S.sort=k;S.shown=0;S.pg=1;log();const b=document.querySelector(`[data-s="${k}"]`);b.focus();return}
if(e.target.id=='all'){S.list.forEach(r=>e.target.checked?S.sel.add(r.k):S.sel.delete(r.k));$$('#tbl tr[data-i]').forEach(t=>{t.classList.toggle('sel',e.target.checked);t.querySelector('input').checked=e.target.checked});return selbar()}
const t=e.target.closest('tr[data-i]');if(!t)return;const r=S.rows[t.dataset.i];if(e.target.closest('.ck')){const i=t.querySelector('input');if(e.target!=i)i.checked=!i.checked;i.checked?S.sel.add(r.k):S.sel.delete(r.k);t.classList.toggle('sel',i.checked);return selbar()}detail(r)};
$('tbl').onkeydown=e=>{if(e.key=='Enter'&&e.target.dataset.i)detail(S.rows[e.target.dataset.i])};
function selbar(){const n=S.sel.size;$('selbar').hidden=!n;$('selN').textContent=nf(n)+' baris dipilih';const a=$('all');if(a){a.checked=n>0&&n>=S.list.length;a.indeterminate=n>0&&n<S.list.length}}
$('selClear').onclick=()=>{S.sel.clear();log()};
$$('#view button').forEach(b=>b.onclick=()=>{S.view=b.dataset.v;keep('tampilan',S.view);S.shown=0;delete $('raw').dataset.ok;log();more()});
let qt;$('q').oninput=()=>{clearTimeout(qt);qt=setTimeout(reset,140)};F.forEach(([i])=>$(i).onchange=reset);
$('fb').onclick=()=>{const h=$('fp').hidden=!$('fp').hidden;$('fb').setAttribute('aria-expanded',!h)};
$('chips').onclick=e=>{const c=e.target.dataset.c;if(!c)return;if(c=='*'){F.forEach(([i])=>$(i).value='');$('q').value=''}else $(c).value='';reset()};
function go(f){F.forEach(([i])=>$(i).value='');$('q').value='';for(const k in f)$(k).value=f[k];S.shown=0;S.pg=1;S.sel.clear();if(S.page=='log'){log();more()}else location.hash='log'}

/* Detail */
function detail(r){if(r.type=='Alarm')return alarmDetail(r);const same=r.num&&r.type!='Internal'?S.rows.filter(x=>x!=r&&x.type!='Internal'&&x.num==r.num).reverse():[];
const d=[['Waktu',tgl(r.date)+', '+r.time],['Arah',r.type],['Ekstensi',r.ext],['Jalur CO',r.co],['Nama speed dial',r.name],['Kategori',r.cat],['Dering',r.ring<0?'':r.ring+' detik'],['Durasi',r.dur<0?'':dur(r.dur)],['Kode akun',r.acc],['Kode kondisi',r.cd]].filter(x=>x[1]);
$('slT').textContent='Detail panggilan';
$('slB').innerHTML=`<div class="big-no">${r.type=='Lain'?esc(r.raw):r.type=='Internal'?`${esc(r.ext)} ke ${esc(r.num)}`:esc(r.num)||'Nomor tidak tercatat'}</div>${bad(r)}${r.cut&&r.name?'<small>Kolom nomor PABX penuh, jadi digit terakhir mungkin terpotong.</small>':''}<dl>${d.map(([a,b])=>`<dt>${a}</dt><dd>${esc(b)}</dd>`).join('')}</dl><h2>Teks asli</h2><div class="rawbox" tabindex="0">${esc(r.raw)}</div><div class="acts" style="justify-content:start">${r.num?`<button class="btn p" id="dn">${ico('copy')}Salin nomor</button>`:''}<button class="btn" id="dr">Salin baris</button></div>${same.length?`<h2 style="margin-top:24px">Panggilan lain dengan nomor ini</h2>${same.slice(0,6).map(x=>`<div class="oth"><span>${tgl(x.date)}, ${x.time}<small>${x.type}, ekstensi ${esc(x.ext)}</small></span><span>${dur(x.dur)}</span></div>`).join('')}<button class="lnk" id="ds" style="margin-top:9px">Lihat semua ${nf(same.length+1)} panggilan</button>`:''}`;
if($('dn'))$('dn').onclick=()=>clip(r.num,'Nomor disalin');$('dr').onclick=()=>clip(r.raw,'Baris disalin');if($('ds'))$('ds').onclick=()=>{$('slide').close();go({q:r.num})};$('slide').showModal()}
$('slX').onclick=()=>$('slide').close();$('slide').onclick=e=>{if(e.target==$('slide')&&e.clientX<$('slide').getBoundingClientRect().left)$('slide').close()};

/* Salin dan ekspor */
async function clip(text,msg,html){try{if(html)await navigator.clipboard.write([new ClipboardItem({'text/plain':new Blob([text],{type:'text/plain'}),'text/html':new Blob([html],{type:'text/html'})})]);else await navigator.clipboard.writeText(text)}
catch{const a=document.createElement('textarea');a.value=text;(document.querySelector('dialog[open]')||document.body).append(a);a.select();document.execCommand('copy');a.remove()}toast(msg)}
const picked=()=>S.sel.size?S.rows.filter(r=>S.sel.has(r.k)):S.chrono||[];
const rawText=L=>L.map(r=>r.raw).join('\r\n')+'\r\n';
const CSVH=['Waktu','Arah','Ekstensi','Nama','CO','Nomor','Tanda speed dial','Kategori','Dering (detik)','Durasi (detik)','Status','Estimasi biaya (Rp)','Dasar tarif','Catatan','Terakhir diubah'];
const cells=r=>[`${r.date} ${r.time}:00`,r.type,r.ext,'',r.co,r.type=='Internal'?'EXT'+r.num:r.num||'Tidak tercatat',r.name,r.cat,r.ring<0?'':r.ring,r.dur<0?'':r.dur,r.status,'','','',''];
function save(name,text,type){const a=document.createElement('a');a.href=URL.createObjectURL(new Blob([text],{type}));a.download=name;a.click();setTimeout(()=>URL.revokeObjectURL(a.href),5000)}
const copyRaw=()=>{const L=picked();L.length?clip(rawText(L),nf(L.length)+' baris disalin'):toast('Tidak ada baris untuk disalin',true)};
$('copy').onclick=$('selCopy').onclick=copyRaw;
const menu=o=>{$('em').hidden=!o;$('eb').setAttribute('aria-expanded',o)};$('eb').onclick=e=>{e.stopPropagation();menu($('em').hidden)};document.addEventListener('click',()=>menu(false));
$('em').onclick=e=>{const x=e.target.closest('[data-x]');if(!x)return;let L=picked();if(!L.length)return toast('Tidak ada baris untuk diekspor',true);const n=`${S.from}_${S.to}`;
if(x.dataset.x=='txt'){save(`smdr-asli-${n}.txt`,rawText(L),'text/plain');return toast(nf(L.length)+' baris diunduh')}
L=L.filter(r=>ARAH.includes(r.type));
if(x.dataset.x=='csv'){const q=v=>{v=String(v);if(/^[=+@]/.test(v))v="'"+v;return /[",\s]/.test(v)?'"'+v.replace(/"/g,'""')+'"':v};save(`riwayat-panggilan-${n}.csv`,'\ufeff'+[CSVH,...L.map(cells)].map(r=>r.map(q).join(',')).join('\r\n')+'\r\n','text/csv');return toast(nf(L.length)+' panggilan diunduh')}
const m=[CSVH.slice(0,11),...L.map(r=>cells(r).slice(0,11))];clip(m.map(r=>r.join('\t')).join('\r\n'),nf(L.length)+' panggilan disalin','<table>'+m.map(r=>'<tr>'+r.map(v=>`<td style="mso-number-format:'\\@'">${esc(v)}</td>`).join('')+'</tr>').join('')+'</table>')};

/* Dasbor */
function dash(){const R=S.rows.filter(r=>ARAH.includes(r.type)),n=t=>R.filter(r=>r.type==t).length,inn=n('Masuk'),out=n('Keluar'),mis=R.filter(r=>r.status=='Tak terjawab').length,talk=t=>R.reduce((a,r)=>a+(r.type==t&&r.dur>0?r.dur:0),0);
const C=[['Total panggilan',R.length,nf(n('Internal'))+' internal',{},''],['Masuk',inn,'Bicara '+lama(talk('Masuk')*1e3),{fType:'Masuk'},'Masuk'],['Keluar',out,'Bicara '+lama(talk('Keluar')*1e3),{fType:'Keluar'},'Keluar'],['Tak terjawab',mis,inn?(mis/inn*100).toLocaleString('id-ID',{maximumFractionDigits:1})+'% dari panggilan masuk':'Belum ada panggilan masuk',{fStatus:'Tak terjawab'},'']];
$('stats').innerHTML=C.map((c,i)=>`<button class="card stat" data-n="${i}"><span>${c[4]?`<i class="sw3 ${c[4]}"></i>`:''}${c[0]}</span><b>${nf(c[1])}</b><small>${c[2]}</small></button>`).join('');$$('#stats button').forEach(b=>b.onclick=()=>go(C[b.dataset.n][3]));
const days=Math.round((new Date(S.to)-new Date(S.from))/864e5)+1,mode=days==1?'jam':days<=62?'hari':'bulan',B=new Map;
if(mode=='jam'){const hs=R.map(r=>+r.time.slice(0,2)),a=Math.min(7,...hs),b=Math.max(17,...hs);for(let h=a;h<=b;h++)B.set(String(h).padStart(2,'0'),{})}
else for(let i=0;i<days;i++){const d=new Date(S.from+'T12:00');d.setDate(d.getDate()+i);B.set(ymd(d).slice(0,mode=='hari'?10:7),{})}
const key=r=>mode=='jam'?r.time.slice(0,2):r.date.slice(0,mode=='hari'?10:7);R.forEach(r=>{const b=B.get(key(r));if(b)b[r.type]=(b[r.type]||0)+1});
const lab=k=>mode=='jam'?k+'.00':mode=='hari'?tgl(k):BL[+k.slice(5)-1]+' '+k.slice(0,4),sh=k=>mode=='jam'?k:mode=='hari'?+k.slice(8):BL[+k.slice(5)-1];
$('chartT').textContent='Panggilan per '+mode;$('chartBtn').textContent=S.table?'Lihat grafik':'Lihat tabel';$('legend').innerHTML=S.table?'':ARAH.map(t=>`<span><i class="sw3 ${t}"></i>${t}</span>`).join('');
const E=[...B],sum=b=>ARAH.reduce((a,t)=>a+(b[t]||0),0),peak=Math.max(2,...E.map(e=>sum(e[1])));let step=10**Math.floor(Math.log10(peak)),top=[1,2,4,6,8,10].map(x=>x*step).find(x=>x>=peak);if(top<2)top=2;
$('chart').hidden=S.table;$('chartTbl').hidden=!S.table;if(S.table)tChart.set(E.map(([k,b])=>({t:k,lab:lab(k),Masuk:b.Masuk||0,Keluar:b.Keluar||0,Internal:b.Internal||0,sum:sum(b)})));
else{const ev=Math.ceil(E.length/(innerWidth<720?7:16));$('chart').innerHTML=`<div class="plot"><div class="yax"><span>${nf(top)}</span><span>${nf(top/2)}</span><span>0</span></div><div class="bars">${E.map(([k,b],i)=>`<button class="col" data-b="${i}" aria-label="${lab(k)}: ${ARAH.map(t=>t+' '+(b[t]||0)).join(', ')}">${ARAH.filter(t=>b[t]).map(t=>`<i class="${t}" style="height:${b[t]/top*100}%"></i>`).join('')}</button>`).join('')}</div><span></span><div class="xax">${E.map(([k],i)=>`<span>${i%ev?'':sh(k)}</span>`).join('')}</div></div>`;
$$('.col').forEach(c=>{const[k,b]=E[c.dataset.b];const show=()=>{const t=$('tip'),q=c.getBoundingClientRect();t.innerHTML=`<b>${lab(k)}</b>`+ARAH.map(x=>`<div><i class="sw3 ${x}"></i>${x}<b>${nf(b[x]||0)}</b></div>`).join('');t.hidden=false;t.style.left=Math.max(8,Math.min(innerWidth-t.offsetWidth-8,q.left+q.width/2-t.offsetWidth/2))+'px';t.style.top=Math.max(8,q.top-t.offsetHeight+30)+'px'};c.onmouseenter=c.onfocus=c.onclick=show;c.onmouseleave=c.onblur=()=>$('tip').hidden=true})}
const X={};R.forEach(r=>X[r.ext]=(X[r.ext]||0)+1);const top6=Object.entries(X).sort((a,b)=>b[1]-a[1]).slice(0,7);
$('topx').innerHTML=top6.length?top6.map(([k,v])=>`<button class="hb" data-e="${esc(k)}"><b>${esc(k)}</b><span><i style="width:${v/top6[0][1]*100}%"></i></span><span>${nf(v)}</span></button>`).join(''):'<p>Belum ada panggilan pada rentang ini.</p>';$$('.hb').forEach(b=>b.onclick=()=>go({fExt:b.dataset.e}));
tLast.set(S.rows);const Y={};R.forEach(r=>{const y=Y[r.ext]=Y[r.ext]||{ext:r.ext,sum:0,Masuk:0,Keluar:0,Internal:0,na:0,dur:0};y.sum++;y[r.type]++;if(r.status=='Tak terjawab')y.na++;if(r.dur>0)y.dur+=r.dur});tRecap.set(Object.values(Y))}
const N0=(k,n)=>({k,n,num:1,html:r=>nf(r[k])});
const tLast=DT($('latest'),{cols:COL.map(([k,n,num])=>({k,n,num,hm:k=='co'||k=='ring'})),row:r=>row(r,0),on:detail,sort:['t',-1],per:10,live:true,ph:'Cari ekstensi, nama, nomor',filters:[['type','Arah'],['status','Status']],text:r=>r.raw+' '+r.type+' '+r.status+' '+r.cat,empty:'Belum ada panggilan',emptyP:'Data muncul otomatis setelah PABX mengirimnya.'});
const tRecap=DT($('recap'),{cols:[{k:'ext',n:'Ekstensi',html:r=>`<b>${esc(r.ext)}</b>`},N0('sum','Total'),N0('Masuk','Masuk'),N0('Keluar','Keluar'),N0('Internal','Internal'),N0('na','Tak terjawab'),{k:'dur',n:'Lama bicara',num:1,html:r=>dur(r.dur)}],on:r=>go({fExt:r.ext}),sort:['sum',-1],per:10,ph:'Cari ekstensi',text:r=>r.ext,empty:'Belum ada panggilan pada rentang ini'});
const tChart=DT($('chartTbl'),{cols:[{k:'t',n:'Waktu',html:r=>r.lab},N0('Masuk','Masuk'),N0('Keluar','Keluar'),N0('Internal','Internal'),N0('sum','Total')],sort:['t',1],per:10,ph:'Cari waktu',text:r=>r.lab});
$('chartBtn').onclick=()=>{S.table=!S.table;dash()};

/* Rentang tanggal */
$('d1').value=$('d2').value=S.from;
function range(a,b){S.from=a;S.to=b;$('d1').value=a;$('d2').value=b;S.shown=0;delete $('raw').dataset.ok;act(()=>load())()}
$('preset').onchange=e=>{const v=e.target.value;$('custom').hidden=v!='c';if(v=='c')return;v=='y'?range(ago(1),ago(1)):range(ago(+v),ago(0))};
$('d1').onchange=()=>{const a=$('d1').value;if(a)range(a,S.to<a?a:S.to)};$('d2').onchange=()=>{const b=$('d2').value;if(b)range(S.from>b?b:S.from,b)};

/* Riwayat koneksi */
const N={TERHUBUNG:['Terhubung','g'],PUTUS:['Terputus','m'],GAGAL:['Gagal menyambung','a'],DITOLAK:['Login ditolak','m'],DIPUTUS:['Diputus pengguna','i']};
const tEv=DT($('evl'),{cols:[{k:'t',n:'Waktu',html:r=>tgl(r.t.slice(0,10))+', '+esc(r.t.slice(11))},{k:'kindN',n:'Kejadian',html:r=>`<span class="badge ${r.c}">${esc(r.kindN)}</span>`},{k:'text',n:'Keterangan',cls:'wrap'}],sort:['t',-1],per:25,ph:'Cari riwayat',filters:[['kindN','Kejadian']],text:r=>r.t+' '+r.kindN+' '+r.text,empty:'Belum ada riwayat',emptyP:'Isi pengaturan PABX untuk mulai terhubung.'});
function events(e){const n=e.length;S.events=e.map((x,i)=>({t:x.time,text:x.text,kindN:(N[x.kind]||[x.kind])[0],c:(N[x.kind]||[0,'i'])[1],i:n-i}));if(S.page=='koneksi')tEv.set(S.events)}

/* Kondisi PABX */
let G={},AL=null,seen=null;const ST={aktif:['Perlu dicek','m'],pulih:['Sudah pulih','g'],ditangani:['Ditangani','t'],info:['Pemberitahuan','i']};
const lvl=l=>`<span class="badge ${l=='Mayor'?'m':'a'}">${esc(l)}</span>`,ul=a=>'<ul>'+a.map(x=>`<li>${esc(x)}</li>`).join('')+'</ul>';
function groups(){const M=new Map;(AL||[]).forEach(a=>{if(a.state!='aktif')return;const g=M.get(a.id)||{n:0};g.n++;g.a=a;M.set(a.id,g)});return[...M.values()].sort((x,y)=>(y.a.level=='Mayor')-(x.a.level=='Mayor')||(x.a.t<y.a.t?1:-1))}
function cond(){if(!AL)return;const g=groups(),mj=g.filter(x=>x.a.level=='Mayor').length,on=liveNow=='online',c=mj?'major':g.length?'minor':on?'normal':'off';
const t=mj?'Ada gangguan mayor':g.length?'Ada gangguan minor':on?'Tidak ada alarm':'Kondisi belum diketahui',p=(g.length?`${g.length} alarm perlu dicek`:on?'PABX tidak melaporkan gangguan yang belum ditangani':'PABX tidak terhubung')+(g.length&&!on?'. PABX tidak terhubung, jadi alarm terbaru belum terbaca':'');
for(const i of['cond','cond2']){const e=$(i);e.className='card conn '+c;e.querySelector('.ring').innerHTML=ico(c=='normal'?'ok':c=='off'?'link':'alarm');e.querySelector('b').textContent=i=='cond'?'Kondisi PABX: '+t.toLowerCase():t;e.querySelector('p').textContent=p}
$('nAlarm').hidden=!g.length;$('nAlarm').textContent=g.length}
async function alarms(){const a=await get('/api/alarms');a.forEach((x,i)=>{x.i=i;x.t=x.date+' '+x.time;x.stN=ST[x.state][0]});AL=a;const now=new Set(a.filter(x=>x.state=='aktif').map(x=>x.id+x.mark));
if(seen){const n=a.filter(x=>x.state=='aktif'&&!seen.has(x.id+x.mark)).pop();if(n){const m=`Alarm ${n.level.toLowerCase()} #${n.code} ${n.msg}`;toast(m,true);try{if(window.Notification&&Notification.permission=='granted')new Notification('Alarm PABX',{body:m,tag:n.id})}catch{}}now.forEach(x=>seen.add(x))}else seen=now;cond();if(S.page=='pabx')pabx()}
const mark=(g)=>act(async()=>{await post('/api/ack',Object.fromEntries(g.map(x=>[x.a.id,x.a.mark])));await alarms();toast('Alarm ditandai sudah ditangani')});
function pabx(){if(!AL)return;const g=groups();
$('active').innerHTML=g.map((x,i)=>{const k=G[x.a.code];return`<article class="card al-card ${x.a.level=='Mayor'?'major':'minor'}"><div class="al-h"><div><h3>#${esc(x.a.code)} ${esc(x.a.msg)}</h3><p>${lvl(x.a.level)} ${x.n>1?`${nf(x.n)} kali, terakhir `:''}${tgl(x.a.date)}, ${x.a.time}${x.a.sub?`, sub code ${esc(x.a.sub)}`:''}</p></div><button class="btn" data-k="${i}">Tandai ditangani</button></div>${k?`<div class="al-c"><div><b>Kemungkinan penyebab</b>${ul(k.cause)}</div><div><b>Yang bisa dilakukan</b>${ul(k.fix)}</div></div>`:'<p style="margin-top:12px">Kode ini tidak ada di panduan yang Anda lampirkan.</p>'}</article>`}).join('')+(g.length?'<p class="muted">Menandai ditangani hanya mengubah aplikasi ini. Lampu ALARM di PABX padam setelah log error dihapus dari Web Maintenance Console, atau otomatis untuk sebagian kode.</p>':'');
$$('[data-k]').forEach(b=>b.onclick=mark([g[b.dataset.k]]));tAl.set(AL);tG.set(Object.values(G))}
const tAl=DT($('alarms'),{cols:[{k:'t',n:'Waktu',html:r=>tgl(r.date)+', '+r.time},{k:'level',n:'Tingkat',html:r=>lvl(r.level)},{k:'code',n:'Kode',html:r=>`<b>${esc(r.code)}</b>`},{k:'msg',n:'Pesan',cls:'wrap'},{k:'sub',n:'Sub code'},{k:'stN',n:'Status',html:r=>`<span class="badge ${ST[r.state][1]}">${r.stN}</span>`}],on:alarmDetail,sort:['t',-1],per:10,ph:'Cari kode atau pesan',filters:[['level','Tingkat'],['stN','Status'],['code','Kode']],text:r=>r.raw+' '+r.stN+' '+r.level,empty:'Belum ada alarm dalam 90 hari terakhir',emptyP:'Alarm muncul di sini begitu PABX mengirimnya.'});
const tG=DT($('guide'),{cols:[{k:'code',n:'Kode',html:r=>`<b>${r.code}</b>`},{k:'msg',n:'Pesan',cls:'wrap'},{k:'jenis',n:'Jenis',html:r=>`<span class="badge ${r.info?'i':'a'}">${r.jenis}</span>`},{k:'lampu',n:'Lampu ALARM'}],on:r=>alarmDetail({code:r.code}),sort:['code',1],per:10,ph:'Cari kode, pesan, atau solusi',filters:[['jenis','Jenis'],['lampu','Lampu']],text:r=>[r.code,r.msg,r.jenis,...r.cause,...r.fix].join(' ')});
function alarmDetail(r){const k=G[r.code],msg=r.msg||r.name||k&&k.msg||'';$('slT').textContent=r.raw?'Detail alarm':'Panduan kode alarm';
const d=r.raw?[['Waktu',tgl(r.date)+', '+r.time],['Tingkat',r.level],['Sub code',r.sub],['Status',r.stN||'']].filter(x=>x[1]):[];
$('slB').innerHTML=`<div class="big-no">#${esc(r.code)} ${esc(msg)}</div>${d.length?`<dl>${d.map(([a,b])=>`<dt>${a}</dt><dd>${esc(b)}</dd>`).join('')}</dl>`:''}${k?`<h3>Kemungkinan penyebab</h3>${ul(k.cause)}<h3>Yang bisa dilakukan</h3>${ul(k.fix)}${k.note?`<div class="note">${esc(k.note)}</div>`:''}<h3>Lampu ALARM di PABX</h3><p class="muted">${k.auto?(k.led?'Menyala merah, lalu padam otomatis setelah gangguan pulih.':'Padam otomatis setelah gangguan pulih.'):k.led?'Menyala merah. Padam setelah log error mayor atau minor dihapus dari Web Maintenance Console.':'Tidak menyala untuk kode ini.'}</p>`:'<p>Kode ini tidak ada di panduan yang Anda lampirkan.</p>'}${r.raw?`<h3>Teks asli</h3><div class="rawbox" tabindex="0">${esc(r.raw)}</div><button class="btn" id="dr">Salin baris</button>`:''}`;if($('dr'))$('dr').onclick=()=>clip(r.raw,'Baris disalin');$('slide').showModal();$('slide').scrollTop=0}
function bell(){const p=window.Notification?Notification.permission:'denied';$('notif').querySelector('span').textContent=p=='granted'?'Notifikasi aktif':p=='denied'?'Notifikasi diblokir browser':'Aktifkan notifikasi';$('notif').disabled=p!='default'}
$('notif').onclick=act(async()=>{await Notification.requestPermission();bell()});bell();

/* Pengaturan */
async function settings(){const c=await get('/api/config'),f=$('frm').elements;f.host.value=c.host;f.port.value=c.port;f.user.value=c.user;f.password.value='';f.idleMinutes.value=c.idleMinutes;f.autoConnect.checked=c.autoConnect;$('ph').textContent=c.hasPassword?'Sudah tersimpan. Kosongkan jika tidak diubah.':'Sama dengan yang Anda ketik di HyperTerminal.';$('err').textContent='';$('dir').textContent=c.logDir;return c}
$('eye').onclick=()=>{const p=$('frm').elements.password,s=p.type=='password';p.type=s?'text':'password';$('eye').setAttribute('aria-label',s?'Sembunyikan password':'Tampilkan password')};
$('frm').onsubmit=async e=>{e.preventDefault();const f=e.target.elements;try{await post('/api/config',{host:f.host.value,port:+f.port.value,user:f.user.value,password:f.password.value,idleMinutes:+f.idleMinutes.value,autoConnect:f.autoConnect.checked});toast('Pengaturan disimpan');location.hash='dasbor'}catch(x){$('err').textContent=x.message}};
/* Pindah folder log */
async function browse(p){const l=await get('/api/dirs?path='+encodeURIComponent(p));$('mvL').dataset.p=l.parent;$('mvU').disabled=!l.path;$('mvI').value=l.path;$('mvE').textContent='';const nm=d=>l.path?d.slice(l.path.length).replace(/^[\\/]/,''):d;
$('mvL').innerHTML=l.dirs.length?l.dirs.map(d=>`<button type="button" data-d="${esc(d)}">${ico('folder')}<span>${esc(nm(d))}</span></button>`).join(''):'<p>Tidak ada subfolder. Folder ini tetap bisa dipakai.</p>';$('mvL').scrollTop=0}
const nav=p=>browse(p).catch(e=>$('mvE').textContent=e.message);
$('bm').onclick=act(async()=>{const c=await get('/api/config');$('mvE').textContent='';$('mv').showModal();try{await browse(c.logDir)}catch{await browse('')}});
$('mvL').onclick=e=>{const b=e.target.closest('[data-d]');if(b)nav(b.dataset.d)};$('mvU').onclick=()=>nav($('mvL').dataset.p||'');$('mvX').onclick=()=>$('mv').close();$('mvI').onkeydown=e=>{if(e.key=='Enter'){e.preventDefault();nav(e.target.value.trim())}};
$('mvS').onclick=async()=>{const b=$('mvS');b.disabled=true;b.textContent='Memindahkan';try{await post('/api/logdir',{path:$('mvI').value.trim(),move:$('mvM').checked});$('mv').close();toast('Folder log sudah dipindah');await settings()}catch(x){$('mvE').textContent=x.message}finally{b.disabled=false;b.textContent='Pakai folder ini'}};
$('bf').onclick=act(()=>post('/api/folder'));
$('bq').onclick=act(async()=>{if(!await ask('Tutup aplikasi?','Log berhenti direkam. Jika hanya ingin menutup halaman, tutup tab browser saja.','Tutup aplikasi'))return;quit=true;await post('/api/quit');dead('Aplikasi sudah ditutup. Tab ini boleh ditutup.')});
function dead(m){$('pill').className='dead';$('pillt').textContent='Tidak berjalan';$('conn').className='card conn dead';$('ct').textContent='Aplikasi tidak berjalan';$('cd').textContent=m;$('alert').hidden=false;$('alert').textContent=m}

addEventListener('keydown',e=>{if(e.key=='Escape'){document.body.classList.remove('nav');menu(false)}if(e.key=='/'&&S.page=='log'&&!e.target.matches('input,select,textarea')){e.preventDefault();$('q').focus()}});
async function tick(){if(quit)return;try{st=await get('/api/status');paint();const t=ago(0);
if(t!=today){const o=today;today=t;if(S.to==o){const p=$('preset').value;if(p!='c'&&p!='y')range(ago(+p),t)}}
if(st.seq!=seq){const s=st.seq,first=seq<0;await load(!first);await alarms();seq=s}
if(st.eventSeq!=eseq){const s=st.eventSeq;events(await get('/api/events'));eseq=s}}
catch{dead('Buka lagi smdr-monitor.exe. Log yang sudah tersimpan tetap aman.')}
$('splash').classList.add('done');setTimeout(tick,1000)}
skeleton();route();get('/kamus.json').then(k=>{k.forEach(x=>{x.jenis=x.info?'Pemberitahuan':'Gangguan';x.lampu=x.led?'Menyala':'';G[x.code]=x});if(S.page=='pabx')pabx()}).catch(()=>{});tick();get('/api/config').then(c=>{if(!c.host)location.hash='pengaturan'}).catch(()=>{});
