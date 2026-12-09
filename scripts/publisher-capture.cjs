'use strict';
// Local, one-shot native web publishing diagnostics. No cookie export, raw HAR,
// credential logging, private API replay, stealth options or automatic retries.
const fs = require('node:fs');
const path = require('node:path');
const { chromium } = require(process.env.GRAMRIFT_CAPTURE_PLAYWRIGHT);
const { setTimeout: sleep } = require('node:timers/promises');
const mode = process.env.GRAMRIFT_CAPTURE_MODE;
const folder = process.env.GRAMRIFT_CAPTURE_SPECIMEN;
const output = process.env.GRAMRIFT_CAPTURE_OUTPUT;
const publish = process.env.GRAMRIFT_CAPTURE_PUBLISH === '1';
const photo = path.join(folder, 'Mail.png');
const videos = fs.readdirSync(folder).filter(n => /^loading.*\.mp4$/i.test(n));
const files = mode === 'Feed' ? [photo] : mode === 'Reel' ? videos.map(n=>path.join(folder,n)) : mode === 'Carousel' ? [photo,...videos.map(n=>path.join(folder,n))] : [];
if (!['Feed','Reel','Carousel'].includes(mode) || (mode!=='Feed'&&videos.length!==1) || !files.length || files.some(f=>!fs.existsSync(f)||!fs.statSync(f).isFile()||fs.statSync(f).size===0)) {
 console.error('Missing or ambiguous specimen files: Mail.png and exactly one LOADING*.mp4 as needed.'); process.exit(1);
}
const known = new Set(('input data variables payload media medias posts media_dict children_metadata upload_id client_sidecar_id media_type source_type configure_mode caption text id pk code user owner status statusCode error errors message success result upload_media_width upload_media_height upload_media_duration_ms image_width image_height width height duration is_sidecar is_clips_video is_unified_video for_album extract_cover_frame video_format video_transform disable_comments like_and_view_counts_disabled igtv_share_preview_to_feed video_subtitles_enabled is_meta_only_post media_share_flow share_to_threads archive_only cover_upload_id cover_photo upload_type fb_api_req_friendly_name friendly_name operationName doc_id fb_dtsg lsd jazoest __a __user __req __rev __hs __hsi __s __d __comet_req __spin_r __spin_b __spin_t __dyn __csr __ccg server_timestamps av csrf_token csrftoken xdt_api__v1__media__configure xdt_api__v1__media__configure_sidecar is_photo story_media_creation_params reel_media_creation_params original_width original_height client_context creation_session_id').split(' '));
const safeEnum = new Set(['ok','fail','error','success','completed','pending','processing','library','creation_flow','true','false','photo','video','reel','carousel']);
function shape(x,d=0){
 if(d>6)return 'truncated';
 if(x===null)return 'null';
 if(Array.isArray(x))return x.length?[shape(x[0],d+1)]:[];
 if(typeof x==='object'){const out={};for(const k of Object.keys(x).slice(0,80)){if(!known.has(k)){out._other_fields='redacted';continue}out[k]=shape(x[k],d+1)}return out}
 return typeof x;
}
function endpoint(raw){
 let u;try{u=new URL(raw)}catch{return null}
 if(u.protocol!=='https:'||!['www.instagram.com','instagram.com','i.instagram.com'].includes(u.hostname))return null;
 const p=u.pathname.replace(/\/$/,'');
 if(/^\/rupload_ig(photo|video)\//.test(p))return u.hostname+p.replace(/\/rupload_ig(photo|video)\/.*/, '/rupload_ig$1/{upload}');
 if(/^\/api\/v1\/media\/(?:configure(?:_to_(?:story|clips)|_sidecar)?|upload_finish)$/.test(p)||['/api/graphql','/graphql/query','/ajax/instagram/configure','/ajax/instagram/configure_sidecar','/ajax/instagram/configure_to_clips'].includes(p))return u.hostname+p;
 if(/^\/ajax\/.*(?:configure|publish)/i.test(p))return u.hostname+'/ajax/{publish_operation}';
 return null;
}
function parseJSON(s){try{return JSON.parse(s.replace(/^\uFEFF/,'').trim().replace(/^for\s*\(;;\);\s*/,''))}catch{return null}}
function requestShape(req){
 const ep=endpoint(req.url());if(!ep||req.method()!=='POST')return null;
 const row={method:'POST',endpoint:ep,at_ms:Date.now()-started};
 if(ep.includes('/rupload_')){
  const h=req.headers();const params=parseJSON(h['x-instagram-rupload-params']||'');
  if(params)row.payload_shape=shape(params);
  row.content_type=(h['content-type']||'').split(';')[0].match(/^(image\/jpeg|image\/png|video\/mp4|application\/octet-stream)$/)?.[0]||'other';
  return row;
 }
 const body=req.postData();if(!body||body.length>65536){row.body_unavailable=true;return row}
 const json=parseJSON(body);if(json&&typeof json==='object'){row.payload_shape=shape(json);return row}
 const f=new URLSearchParams(body);
 row.form_fields=[...new Set([...f.keys()].filter(k=>known.has(k)))].sort();
 if([...f.keys()].some(k=>!known.has(k)))row.form_fields.push('_other_fields_redacted');
 for(const k of ['fb_api_req_friendly_name','friendly_name','operationName']){const v=f.get(k)||'';if(/^[A-Za-z][A-Za-z0-9_]{0,119}(Query|Mutation|Subscription)$/.test(v)){row.operation=v;break}}
 const doc=f.get('doc_id')||'';if(/^\d{10,30}$/.test(doc))row.doc_id=doc;
 for(const k of ['variables','payload','data','children_metadata']){const v=f.get(k);if(v){const x=parseJSON(v);if(x)row[k+'_shape']=shape(x)}}
 const enums={};for(const k of ['source_type','media_share_flow','configure_mode','media_type','is_clips_video','is_sidecar','is_unified_video','extract_cover_frame']){const v=f.get(k);if(v!==null&&(safeEnum.has(v.toLowerCase())||/^[0-3]$/.test(v)))enums[k]=v}
 if(Object.keys(enums).length)row.safe_flags=enums;
 return row;
}
let started=Date.now(),records=[],requests=new Map(),active=false,shared=false,outcome='not_started',stage='login';
const responseTasks=new Set();
let checkpointTimer, checkpointError=false;
function saveReport(final=false){
 const tmp=output+'.tmp';
 const data={schema:'gramrift.publisher-capture.v1',mode,stage,outcome,share_clicked:shared,complete:final,records};
 fs.writeFileSync(tmp,JSON.stringify(data,null,2),{mode:0o600});
 fs.renameSync(tmp,output);
}
function checkpoint(){
 try{saveReport()}catch{if(!checkpointError){checkpointError=true;console.error('Could not update the partial capture report; final save will be attempted.')}}
}
function setStage(next){stage=next;console.log('Stage: '+next);checkpoint()}
function attach(page){
 page.on('request',req=>{if(!active||records.length>=300)return;try{const row=requestShape(req);if(row){records.push(row);requests.set(req,row)}}catch{}});
 page.on('response',res=>{const row=requests.get(res.request());if(!row)return;requests.delete(res.request());row.http_status=res.status();const h=res.headers();const type=(h['content-type']||'').split(';')[0];row.response_type=/json/i.test(type)?'json':/html/i.test(type)?'html':'other';
 const size=Number(h['content-length']);if(Number.isSafeInteger(size)&&size>=0)row.response_bytes=size;
 // Known-length JSON, plus configure JSON without Content-Length. Retain only bounded shape, never raw response text or IDs.
 if(row.response_type==='json'&&((Number.isSafeInteger(size)&&size>0&&size<=262144)||(!Number.isFinite(size)&&/\/api\/v1\/media\/configure/.test(row.endpoint)))){const task=(async()=>{try{const b=await res.body();if(b.length>262144)return;row.response_bytes=b.length;const j=parseJSON(b.toString('utf8'));if(j&&typeof j==='object'){row.response_shape=shape(j);const p=j.payload||j;const st=String(p.status||'').toLowerCase();if(safeEnum.has(st))row.response_status=st;row.has_media_identity=Boolean(p.media?.pk||p.media?.id||p.medias?.some?.(m=>m.media_dict?.pk||m.media_dict?.id));}}catch{}})();responseTasks.add(task);task.finally(()=>responseTasks.delete(task));}
 });
}
async function unique(locators,timeout=15000){
 const end=Date.now()+timeout;
 while(Date.now()<end){
  for(const l of locators){const matches=await l.count();if(matches>20)continue;const visible=[];for(let i=0;i<matches;i++){const n=l.nth(i);if(await n.isVisible())visible.push(n)}
   if(visible.length===1)return visible[0];}
  await sleep(300);
 }
 throw new Error('control_not_unique_or_missing');
}
const createNames=/^(Create|Buat)$/i;
const nextNames=/^(Next|Selanjutnya|Berikutnya)$/i;
const shareNames=/^(Share|Bagikan)$/i;
const loginTimeout=5*60*1000;
async function loginReady(page){
 const end=Date.now()+loginTimeout;
 console.log('Login manually in the Chrome window. Complete any verification yourself.');
 while(Date.now()<end){
  if(page.isClosed())throw Error('browser_closed');
  if(new URL(page.url()).hostname==='www.instagram.com'){
   try{return await unique([page.getByRole('link',{name:createNames}),page.getByRole('button',{name:createNames}),page.getByText(createNames,{exact:true})],1200)}catch{}
  }
  await sleep(800);
 }
 throw Error('login_timeout');
}
function controls(scope,names){return [scope.getByRole('button',{name:names}),scope.getByText(names,{exact:true})]}
async function main(){
 let browser;
 try{
  fs.mkdirSync(path.dirname(output),{recursive:true});
  // Reserve this unique report path before any real publication is attempted.
  fs.writeFileSync(output,JSON.stringify({schema:'gramrift.publisher-capture.v1',mode,stage,outcome,share_clicked:false,complete:false,records:[]},null,2),{flag:'wx',mode:0o600});
  console.log('Partial capture available: '+output);
  checkpointTimer=setInterval(checkpoint,2000);checkpointTimer.unref();
  browser=await chromium.launch({channel:'chrome',headless:false});
  const ctx=await browser.newContext({locale:'en-US',viewport:{width:1440,height:900}});
  const page=await ctx.newPage();attach(page);
  await page.goto('https://www.instagram.com/',{waitUntil:'domcontentloaded'});
  const create=await loginReady(page);
  started=Date.now();active=true;setStage('create');
  await create.click();
  const names=mode==='Reel'?/^(Reel|Reels)$/i:/^(Post|Postingan)$/i;
  // Some variants open the composer directly; others show a Create submenu.
  let dialog;
  try{dialog=await unique([page.getByRole('dialog')],2500)}catch{
   let choice;
   try{choice=await unique([page.getByRole('menuitem',{name:names}),page.getByRole('button',{name:names}),page.getByRole('link',{name:names}),page.getByText(names,{exact:true})],5000)}
   catch{if(mode!=='Reel')throw Error('create_menu_unavailable');choice=await unique([page.getByRole('menuitem',{name:/^Post$/i}),page.getByText(/^Post$/i,{exact:true})],3000)}
   await choice.click();dialog=await unique([page.getByRole('dialog')],12000);
  }
  setStage('select_files');
  // Require the visible create dialog and exactly one native file input.
  const input=dialog.locator('input[type=file]');
  await input.waitFor({state:'attached',timeout:15000});
  if(await input.count()!==1)throw Error('ambiguous_file_input');
  if(mode==='Carousel'&&!(await input.evaluate(e=>e.multiple)))throw Error('carousel_multiple_input_unavailable');
  await input.setInputFiles(files);
  setStage('edit');
  for(let i=0;i<3;i++){
   const share=dialog.getByRole('button',{name:shareNames});
   const caption=dialog.locator('textarea[placeholder], [contenteditable=true][role=textbox], [contenteditable=true][aria-label]');
   if(await share.count()===1&&await share.isVisible())break;
   const next=await unique(controls(dialog,nextNames),20000);await next.click();await sleep(1000);
   if(await caption.count()===1&&await caption.isVisible())break;
  }
  setStage('caption');
  const captionText='GramRift protocol test — '+mode;
  const caption=await unique([dialog.getByRole('textbox',{name:/caption|keterangan/i}),dialog.locator('textarea[placeholder*="caption" i], [contenteditable=true][aria-label*="caption" i]'),dialog.locator('textarea, [contenteditable=true][role=textbox]')],15000);
  await caption.fill(captionText);
  const actual=await caption.evaluate(e=>e.value??e.textContent??'');
  if(actual.trim()!==captionText)throw Error('caption_not_confirmed');
  const share=await unique(controls(dialog,shareNames),15000);
  if(!publish){outcome='dry_run_no_share';return}
  if(new URL(page.url()).hostname!=='www.instagram.com')throw Error('unexpected_origin');
  setStage('share');shared=true;checkpoint();await share.click({timeout:15000});
  // Only one click. A missing success signal does not justify re-posting.
  setStage('observe');console.log('Share clicked once. Capture is saved incrementally; checking confirmation.');
  const success=page.getByText(/^(Your (post|reel) has been shared[.!]?|Post shared[.!]?|Reel shared[.!]?|Postingan Anda telah dibagikan[.!]?|Reel Anda telah dibagikan[.!]?)$/i);
  try{await unique([success],mode==='Feed'?25000:90000);outcome='ui_shared_confirmed'}catch{outcome='share_clicked_unverified'}
  await sleep(3000);
 }catch{
  outcome=shared?'share_clicked_unverified':'stopped_before_share';
  console.error('Stopped at stage: '+stage+'. No automatic retry.');
 }finally{
  active=false;clearInterval(checkpointTimer);
  await Promise.race([Promise.allSettled([...responseTasks]),sleep(3000)]);
  try{if(checkpointTimer){saveReport(true);console.log('Capture saved: '+output+' | '+outcome+' | '+records.length+' records')}}catch{console.error('Final save failed. Check the partial report: '+output);process.exitCode=1}finally{if(browser)await browser.close().catch(()=>{})}
  if(!['ui_shared_confirmed','dry_run_no_share'].includes(outcome))process.exitCode=2;
 }
}
main().catch(()=>{console.error('Capture could not finish; inspect Instagram before any retry.');process.exitCode=1});
