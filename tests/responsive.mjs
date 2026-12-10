import {chromium} from 'playwright';
import {createServer} from 'node:http';
import {readFileSync,mkdirSync} from 'node:fs';
import {resolve} from 'node:path';
import assert from 'node:assert/strict';

// Entirely synthetic fixture; no live Instagram session or external requests.
const dir=resolve('cmd/gramrift');
const now=Date.now();
const thread={thread_id:'100000000000000000000000000000000000001',thread_fbid:'1000000000000001',thread_key:'10000000000000001',thread_title:'Synthetic conversation with a very long name for overflow testing',viewer_id:'1',users:[{pk:'1',username:'me'},{pk:'2',username:'friend'}],slide_messages:{edges:[{node:{message_id:'mid.2',timestamp_ms:String(now-1000),sender:{igid:'1'},text_body:'A test message with a long unbroken URL https://example.test/abcdefghijklmnopqrstuvwxyzabcdefghijklmnopqrstuvwxyz'}},{node:{message_id:'mid.1',timestamp_ms:String(now-2000),sender:{igid:'2'},text_body:'Hello'}},{node:{message_id:'mid.shared',timestamp_ms:String(now-3000),sender:{igid:'2'},content:{__typename:'SlideMessageXMAContent'}}}]}};
const status={state:'CONNECTED',active:true,account_id:'1',protocol:'fixture',iris_actions:true};
const settings={host:'127.0.0.1',port:18743,ui_enabled:true,chrome:'',auto_reconnect:true,webhook_url:'https://example.test/webhook',webhook_events:['message'],include_outgoing:false,usernames:['fixture'],webhook_secret_set:true,running_address:'127.0.0.1:18743'};
const fixtures={
 '/social/web/user-stories':{source:'experimental_web',items:[{id:'456',username:'fixture-story',user_id:'123',story_action_id:'456_123',has_liked:false,type:'image',context:'story',attachments:[],caption:'Synthetic active story',story_comments:[{id:'1234',username:'example',text:'Fixture comment'}]}]}, '/social/shared/mid.shared':{source:'message_preview',notice:'Full media unavailable; displaying the observed DM preview only.',items:[{id:'mid.shared',type:'shared preview',permalink:'https://www.instagram.com/reel/B/',attachments:[{type:'audio',source_url:'https://fixture.fbcdn.net/shared.wav'}]}]},
 '/social/web/publish-schedule':{items:[]}, '/social/web/publish-pending':{pending:null}, '/social/web/notes':{source:'experimental_web',items:[{id:'99',mine:true,text:'Fixture note'}]}, '/social/web/saved-collections':{source:'experimental_web',items:[]}, '/social/web/stickers':{source:'experimental_web',packs:[]}, '/app/web-commerce/settings':{enabled:false,interval_seconds:180,posts:[]}, '/social/capabilities':{web_state:'CONNECTED',account_id:'1',meta_enabled:false}, '/app/social/settings':{enabled:false,version:'v27.0',user_id:'',token_set:false}, '/social/publisher/jobs':[], '/social/web/stories':{source:'experimental_web',users:[{id:'123',username:'fixture-story'}],items:[]},
 '/app/protocol-center':{state:'complete',contracts:[{operation:'PolarisPostRootQuery',path:'/api/graphql',feature:'Post readback',requires_owned_media:true}],candidates:[{operation:'PolarisPostRootQuery',path:'/api/graphql',doc_id:'12345678901234567',feature:'Post readback',requires_owned_media:true,response_shape_available:false,ambiguous:false}],flows:["all","inbox","messages","message-actions","groups","requests","stories","story-reply","story-comments","story-delete","feed","feed-delete","publisher","reels","reel-delete","carousel","carousel-delete","notes","collections","stickers","presence","people","notifications","calls","realtime","commerce"],report:{id:'1234567890123',flow:'publisher',complete:true,records:[{endpoint:'/api/graphql',operation:'PolarisPostRootQuery',doc_id:'12345678901234567',http_status:200}]},registry:{health:[{operation:'PolarisPostRootQuery',state:'response_ok',ok:3,failed:0,doc_id:'12345678901234567'}],active:[],history:[]},history:[{id:'1234567890123',flow:'publisher',at:new Date(now).toISOString(),records:1}]},
 '/app/doctor/config':{enabled:false,key_set:false,model:'openrouter/free',daily_limit:50,requests_24h:0},
 '/app/doctor/report':{checks:[{name:'Database',status:'ok',detail:'SQLite responsive'}],evidence:{connection:'CONNECTED'}},
 '/app/auto-read':{enabled:false},
 '/user/sample.test':{id:'9007199254740993',username:'sample.test',full_name:'Test Recipient'},
 '/app/hosting':{public_url:'',listen:'127.0.0.1:18743'},
 '/app/access':{role:'admin'},'/app/operators':[], '/app/maintenance':{alert_url:'',backup_hours:24,keep:3},'/app/maintenance/backups':[],
 '/app/operations':{system:{os:'linux',logical_cpus:2,go_heap_bytes:1048576},settings:{health_minutes:15,log_hours:24},profiles:[{id:'default',label:'Test profile',state:'CONNECTED'}],health:{}},
 '/app/keys':[{id:'fixture',label:'Synthetic application',profile:'default',scope:'read'}],
 '/app/audit':[{at:new Date(now).toISOString(),profile:'default',event:'session_state',status:'CONNECTED'}],
 '/app/alerts':[],
 '/app/media/settings':{profile:'default',used_bytes:1048576,settings:{auto_download:false,types:['image','audio','video','gif','sticker'],max_mb:25,quota_mb:512,retention_days:7}},
 '/app/alerts/history':[{id:'fixture-alert',profile:'default',status:'PROTOCOL_INCOMPATIBLE',severity:'error',title:'Protocol incompatibility',detail:'Unexpected protocol response',guidance:'Review diagnostics',at:new Date(now-5000).toISOString(),resolved_at:new Date(now).toISOString(),resolution:'Connected state observed',evidence:{transport:'DGW'}}],
 '/app/statistics':{events:2,received:1,sent:1,delivered:2,pending:0,failed:0,skipped:0},
 '/app/status':status,
 '/app/info':{webhook_configured:true,webhook_events:['message']},
 '/app/profiles':[{id:'default',label:'Default account with a long label',state:'CONNECTED',account_id:'1',active:true}],
 '/app/session':{saved:true,authenticated_at:new Date(now-86400000).toISOString()},
 '/app/diagnostics':{transport:'DGW',state:'CONNECTED',cursor:'123456',protocol_profile:'fixture',deltas:10,reconnects:0},
 '/app/transport':{mode:'dgw'},'/app/recovery':{enabled:false},'/app/deployment':{remote_browser:false},
 '/app/settings':settings,
 '/app/events':[{id:'fixture-event',event:'message.received',account_id:'1',timestamp:new Date(now-1000).toISOString(),data:{thread_id:thread.thread_id,message_id:'mid.1',text:'Hello'},delivery:{configured:true,delivered:true,total:1,completed:1}}],
 '/chats':{id:'1',threads_by_folder:{edges:[{node:{as_ig_direct_thread:thread}}],page_info:{has_next_page:false}}},
 ['/chat/'+thread.thread_key+'/messages']:thread
};
let feed=[];const sends=[];let rejectText=false;
const server=createServer((req,res)=>{
 const url=new URL(req.url,'http://127.0.0.1');
 if(url.pathname==='/app/event-feed'){const after=url.searchParams.get('after');const events=after===null?[]:feed.filter(x=>Number(x.cursor)>Number(after));res.writeHead(200,{'Content-Type':'application/json'});res.end(JSON.stringify({account_id:'1',cursor:String(feed.length),events,reset:false}));return}
 if(req.method==='POST'&&['/send/media','/send/message'].includes(url.pathname)){let chunks=[];req.on('data',c=>chunks.push(c));req.on('end',()=>{sends.push({path:url.pathname,body:Buffer.concat(chunks).toString()});if(rejectText&&url.pathname==='/send/message'){res.writeHead(502,{'Content-Type':'application/json'});res.end(JSON.stringify({error:'Synthetic text rejection'}));return}res.writeHead(200,{'Content-Type':'application/json'});res.end(JSON.stringify({message_id:'mid.sent'+sends.length,timestamp_ms:Date.now()}))});return}
 const files={'/':['index.html','text/html'],'/logo.svg':['logo.svg','image/svg+xml'],'/openapi.json':['openapi.json','application/json']};
 if(files[url.pathname]){const [name,type]=files[url.pathname];res.writeHead(200,{'Content-Type':type});res.end(readFileSync(resolve(dir,name)));return}
 if(req.method!=='GET'||!(url.pathname in fixtures)){res.writeHead(404,{'Content-Type':'application/json'});res.end('{"error":"Fixture endpoint not found"}');return}
 res.writeHead(200,{'Content-Type':'application/json'});res.end(JSON.stringify(fixtures[url.pathname]));
});
await new Promise(r=>server.listen(0,'127.0.0.1',r));
const origin='http://127.0.0.1:'+server.address().port;
const browser=await chromium.launch({headless:true,args:['--autoplay-policy=no-user-gesture-required']});
// Five seconds of synthetic PCM silence are sufficient to exercise actual HTMLMediaElement playback.
const pcm=Buffer.alloc(44+8000*2*5);pcm.write('RIFF');pcm.writeUInt32LE(pcm.length-8,4);pcm.write('WAVEfmt ',8);pcm.writeUInt32LE(16,16);pcm.writeUInt16LE(1,20);pcm.writeUInt16LE(1,22);pcm.writeUInt32LE(8000,24);pcm.writeUInt32LE(16000,28);pcm.writeUInt16LE(2,32);pcm.writeUInt16LE(16,34);pcm.write('data',36);pcm.writeUInt32LE(pcm.length-44,40);
mkdirSync('test-screenshots',{recursive:true});
try{
 for(const [width,height] of [[1440,900],[1024,768],[768,1024],[390,844],[320,568]]){
  const page=await browser.newPage({viewport:{width,height}});
  const errors=[];page.on('pageerror',e=>errors.push(e.message));
  await page.route('**/*',route=>route.request().url()==='https://fixture.fbcdn.net/shared.wav'?route.fulfill({status:200,contentType:'audio/wav',body:pcm}):route.request().url().startsWith(origin+'/')?route.continue():route.abort());
  await page.goto(origin);
  await page.locator('#badge').filter({hasText:'CONNECTED'}).waitFor();
  await page.locator('#recentChats .recent-row').first().waitFor();
  async function navigate(target){const b=page.locator('[data-page="'+target+'"]');if(!await b.isVisible())await page.locator('#moreNav').click();await b.click();}
  async function layout(){
   const header=await page.locator('.toolbar.topbar').boundingBox(),workspace=await page.locator('.workspace').boundingBox();
   assert.ok(header&&workspace&&workspace.y>=header.y+header.height-1,'header and workspace must not overlap');
   const brand=await page.locator('.toolbar .brand').boundingBox(),utils=await page.locator('.toputils').boundingBox();
   assert.ok(brand&&utils&&brand.x+brand.width<=utils.x+1,'brand and account controls must not overlap');
   const b=await page.evaluate(()=>{
    const box=s=>{const e=document.querySelector(s),r=e.getBoundingClientRect();return {x:r.x,y:r.y,right:r.right,bottom:r.bottom,width:r.width,height:r.height,scroll:e.scrollWidth,client:e.clientWidth}};
    const active=[...document.querySelectorAll('.page,.chats')].find(e=>!e.hidden);
    return {window:box('.window'),dock:box('.topbar'),workspace:box('.workspace'),active:active?box('#'+active.id):null,doc:document.documentElement.scrollWidth,vw:innerWidth,vh:innerHeight};
   });
   assert.ok(b.doc<=b.vw+1,'document overflow '+width);
   assert.ok(Math.abs(b.window.x)<=1&&Math.abs(b.window.y)<=1,'shell must start at viewport origin '+width);
   assert.ok(Math.abs(b.window.width-b.vw)<=1&&Math.abs(b.window.height-b.vh)<=1,'shell must fill viewport '+width);
   assert.ok(b.dock.bottom<=b.workspace.y+1,'top navigation overlaps workspace '+width);
   assert.ok(b.dock.x>=0&&b.dock.right<=b.vw+1,'top navigation outside viewport '+width);
   assert.ok(b.active.right<=b.window.right+1,'page exceeds shell '+width);
   assert.ok(b.active.scroll<=b.active.client+2,'horizontal content overflow '+width);
  }
  await layout();
  await page.evaluate(()=>{operationNotice('Fixture success',{status:'verified'});operationError('Fixture failure',Object.assign(new Error('Fixture rejection'),{httpStatus:400,outcomeUnknown:false}));operationNotice('Fixture pending',{status:'submitted_unverified'});operationNotice('Story reply',{status:'acknowledged',transport:'native_web_graphql',message_id:'mid.fixture',verification_required:true});});
  await page.locator('#toastHost .gr-toast[data-level=success]').filter({hasText:'Fixture success'}).waitFor();
  await page.locator('#toastHost .gr-toast[data-level=error]').filter({hasText:'Fixture failure'}).waitFor();
  await page.locator('#toastHost .gr-toast[data-level=warning]').filter({hasText:'Fixture pending'}).waitFor();
  await page.locator('#toastHost .gr-toast[data-level=success]').filter({hasText:'Story reply sent'}).waitFor();
  await page.evaluate(()=>{for(const b of document.querySelectorAll('#toastHost button'))b.click()});
  assert.equal(await page.locator('#noticeBell').count(),0);await page.locator('#openAlerts').click();await page.locator('#alertsDialog').waitFor({state:'visible'});await page.locator('#noticePanel').waitFor({state:'visible'});assert.equal(await page.locator('#incidentPanel').isVisible(),false);await layout();
  await page.locator('#noticeHistory').filter({hasText:'Fixture failure'}).waitFor();
  await page.locator('#noticeFilter').selectOption('error');assert.equal(await page.locator('#noticeHistory .gr-notice-row[data-level=success]').count(),0);
  await page.locator('#noticeReadAll').click();assert.equal(await page.locator('#noticeUnread').isVisible(),false);
  await page.locator('#closeAlerts').click();await page.reload();await page.locator('#badge').filter({hasText:'CONNECTED'}).waitFor();await page.evaluate(()=>{for(const b of document.querySelectorAll('#toastHost button'))b.click()});await page.locator('#openAlerts').click();await page.locator('#noticePanel').waitFor({state:'visible'});
  await page.locator('#noticeHistory').filter({hasText:'Fixture failure'}).waitFor();
  await page.evaluate(()=>{for(const b of document.querySelectorAll('#toastHost button'))b.click()});
  await page.locator('#closeAlerts').click();await navigate('dashboard');await page.locator('#recentChats .recent-row').first().waitFor();
  await layout();
  assert.equal(await page.locator('.topnav .navbtn:visible').count(),7);assert.equal(await page.locator('[data-page]').count(),23);
  assert.equal(await page.locator('.kpi-grid .kpi').count(),3);
  assert.ok(await page.locator('#sentLine').getAttribute('points'));
  await page.screenshot({path:'test-screenshots/overview-'+width+'.png'});
  await page.locator('#overviewCompose').click();
  await page.locator('#newDialog').waitFor({state:'visible'});
  await page.locator('#recipientUsername').fill('sample.test');await page.locator('#lookupRecipient').click();await page.locator('#recipientResult .recipient-info').filter({hasText:'@sample.test'}).waitFor();assert.equal(await page.locator('#sendNew').isEnabled(),true);await page.locator('#recipientUsername').fill('changed.test');assert.equal(await page.locator('#sendNew').isEnabled(),false);await page.locator('#recipientUsername').fill('sample.test');await page.locator('#lookupRecipient').click();await page.locator('#recipientResult .recipient-info').filter({hasText:'@sample.test'}).waitFor();await page.screenshot({path:'test-screenshots/new-message-'+width+'.png'});await page.locator('#closeNew').click();
  for(const p of ['profilesPage','webhooksPage','socialPage','mediaPage','eventsPage','apiPage','settings','chats']){
   await navigate(p);
   await page.locator('#'+p).waitFor({state:'visible'});
   await layout();
   if(p==='webhooksPage'){
    await page.locator('#hookURL').waitFor();
    await page.locator('#hookStatus').filter({hasText:'Configured'}).waitFor();
    assert.equal(await page.locator('#hookURL').inputValue(),settings.webhook_url);
    assert.equal(await page.locator('#hookMessage').isChecked(),true);
    await page.locator('#hookAll').click();
    assert.equal(await page.locator('#hookReaction').isChecked(),true);
    await page.screenshot({path:'test-screenshots/webhooks-'+width+'.png'});
   }
   if(p==='socialPage'){await page.locator('#socialCapability').filter({hasText:'CONNECTED'}).waitFor();await page.locator('#socialItems').filter({hasText:'fixture-story'}).waitFor();await page.locator('#socialItems').getByRole('button',{name:'View stories'}).click();await page.locator('#socialItems').filter({hasText:'Synthetic active story'}).waitFor();await page.getByRole('button',{name:'Like story',exact:true}).waitFor();await page.getByRole('textbox',{name:'Reply to story via DM'}).fill('Test reply');assert.equal(await page.getByRole('button',{name:'Send reply via DM'}).isEnabled(),true);await page.getByRole('button',{name:'Story comments',exact:true}).click();await page.locator('#storyCommentsList').filter({hasText:'Fixture comment'}).waitFor();await page.locator('#storyCommentsClose').click();await layout();await page.reload();await page.locator('#socialPage').waitFor();await page.locator('#socialItems').filter({hasText:'Synthetic active story'}).waitFor();assert.equal(await page.locator('[data-social-tab="0"]').getAttribute('aria-pressed'),'true');await layout();await navigate('commentsPage');await page.locator('#webWatchStatus').filter({hasText:'Disabled'}).waitFor();await layout();await navigate('publisherPage');await page.locator('#webScheduleItems').filter({hasText:'No scheduled publications'}).waitFor();await layout();await page.locator('#webPubKind').selectOption('reel');assert.equal(await page.locator('#webPubFile').getAttribute('accept'),'video/mp4');assert.equal(await page.locator('#webPubFileTitle').textContent(),'MP4 video · required');await page.locator('#webPubCoverLabel').waitFor({state:'visible'});await page.locator('#webPubFile').setInputFiles({name:'test.mp4',mimeType:'video/mp4',buffer:Buffer.from('fixture')});await page.locator('#webPubFilePreview video').waitFor();assert.equal(await page.locator('#webPubFileDrop').isVisible(),false);assert.equal(await page.locator('#webPubFile').isDisabled(),true);assert.equal(await page.locator('#webPubFileCount').textContent(),'✓ Selected');assert.equal(await page.locator('#webPubFile').getAttribute('multiple'),null);await page.locator('#webPubCover').setInputFiles({name:'cover.png',mimeType:'image/png',buffer:Buffer.from('fixture')});assert.equal(await page.locator('#webPubCoverDrop').isVisible(),false);assert.equal(await page.locator('#webPubCover').isDisabled(),true);await page.locator('#webPubFilePreview button[aria-label="Remove file 1"]').click();assert.equal(await page.locator('#webPubFilePreview video').count(),0);assert.equal(await page.locator('#webPubFileDrop').isVisible(),true);assert.equal(await page.locator('#webPubFile').isEnabled(),true);await layout();await page.locator('#webPubKind').selectOption('story-video');assert.equal(await page.locator('#webPubCoverLabel').isVisible(),false);assert.equal(await page.locator('#webPubFile').getAttribute('multiple'),null);await page.locator('#webPubKind').selectOption('carousel');await page.locator('#webPubFile').setInputFiles([{name:'first.png',mimeType:'image/png',buffer:Buffer.from('fixture')},{name:'second.mp4',mimeType:'video/mp4',buffer:Buffer.from('fixture')}]);assert.equal(await page.locator('#webPubFilePreview .publish-preview').count(),2);assert.equal(await page.locator('#webPubFileDrop').isVisible(),true);assert.equal(await page.locator('#webPubFile').isEnabled(),true);await page.locator('#webPubKind').selectOption('story');assert.equal(await page.locator('#webPubCoverLabel').isVisible(),false);assert.equal(await page.locator('#webPubCaption').isVisible(),false);await page.locator('#webPubKind').selectOption('feed');await page.locator('#webPubFile').setInputFiles({name:'feed.png',mimeType:'image/png',buffer:Buffer.from('fixture')});assert.equal(await page.locator('#webPubFileDrop').isVisible(),false);assert.equal(await page.locator('#webPubFile').isDisabled(),true);await page.locator('#webPubFilePreview button[aria-label="Remove file 1"]').click();await layout();await navigate('metaPage');await page.locator('#metaVersion').waitFor();await navigate('notesPage');await page.locator('#socialItems').filter({hasText:'Fixture note'}).waitFor();assert.equal(await page.locator('#socialHeading').textContent(),'Notes');await layout();await navigate('savedPage');await page.locator('#socialItems').getByRole('button',{name:'Create collection'}).waitFor();await layout();await navigate('stickersPage');await page.locator('#socialItems').filter({hasText:'No first-party sticker packs'}).waitFor();await layout();await navigate('presencePage');await page.locator('#presenceConversation').waitFor();await layout();await page.screenshot({path:'test-screenshots/social-'+width+'.png'});}
   if(p==='mediaPage'){await page.locator('#mediaSave:enabled').waitFor();assert.equal(await page.locator('#mediaMax').inputValue(),'25');assert.equal(await page.locator('#mediaTypeimage').isChecked(),true);await page.screenshot({path:'test-screenshots/media-'+width+'.png'});}
   if(p==='settings'){
    assert.equal(await page.locator('#accentColor').count(),0);
    assert.equal(await page.locator('#appearanceMode').count(),0);
    assert.equal(await page.locator('#theme').count(),0);
    assert.equal(await page.locator('.topbar').evaluate(e=>getComputedStyle(e).backgroundColor),'rgb(8, 9, 11)');
    assert.equal(await page.locator('.workspace').evaluate(e=>getComputedStyle(e).backgroundColor),'rgb(240, 240, 240)');
    if(width===1440){
      await page.evaluate(()=>{localStorage.setItem('gramrift-theme','dark');localStorage.setItem('gramrift-accent','#e0b957')});
      await page.reload();await page.locator('#badge').filter({hasText:'CONNECTED'}).waitFor();
      assert.equal(await page.locator('html').getAttribute('data-theme'),null);
      assert.equal(await page.evaluate(()=>localStorage.getItem('gramrift-accent')),null);
      await navigate('settings');
    }
    await layout();
    await navigate('doctorPage');
    await page.locator('#doctorChecks').filter({hasText:'SQLite responsive'}).waitFor();
    assert.equal(await page.locator('#doctorAnalyze').isEnabled(),false);
    await page.locator('#doctorConsent').check();
    assert.equal(await page.locator('#doctorAnalyze').isEnabled(),false);
    await layout();
    await page.screenshot({path:'test-screenshots/doctor-'+width+'.png'});
    await navigate('protocolCenterPage');
    await page.locator('#protocolHealth').filter({hasText:'Post details'}).waitFor();
    await page.locator('#protocolCandidates').getByRole('button',{name:'Check & apply'}).waitFor();
    assert.equal(await page.locator('#protocolCaptureStop').isEnabled(),false);
    assert.equal(await page.locator('#protocolAutoRead').isChecked(),false);
    for(const flow of ["all","inbox","messages","message-actions","groups","requests","stories","story-reply","story-comments","story-delete","feed","feed-delete","publisher","reels","reel-delete","carousel","carousel-delete","notes","collections","stickers","presence","people","notifications","calls","realtime","commerce"]){await page.locator('#protocolCaptureFlow').selectOption(flow);assert.equal(await page.locator('#protocolGuideSteps li').count(),3,'guide missing for '+flow);assert.ok((await page.locator('#protocolGuideNote').textContent()).trim());}await page.locator('#protocolCaptureFlow').selectOption('feed');assert.match(await page.locator('#protocolGuideSteps').textContent(),/Click Profile/);assert.equal(await page.locator('#protocolGuideSteps').evaluate(e=>getComputedStyle(e).listStyleType),'none');assert.equal(await page.locator('#protocolGuideSteps li').first().evaluate(e=>getComputedStyle(e).display),'flex');const repairDisclosure=page.locator('#protocolCenterPage details').filter({has:page.locator('summary',{hasText:'Technical report (optional)'})}).first();await repairDisclosure.locator('summary').click();assert.equal(await repairDisclosure.evaluate(e=>e.open),true);assert.equal(await repairDisclosure.locator('summary').evaluate(e=>getComputedStyle(e).display),'flex');await repairDisclosure.locator('summary').click();await page.locator('#protocolCaptureFlow').selectOption('publisher');const formStyle=await page.locator('#protocolCaptureFlow').evaluate(e=>({radius:getComputedStyle(e).borderRadius,appearance:getComputedStyle(e).appearance,enhanced:CSS.supports('appearance','base-select')&&CSS.supports('selector(::picker(select))')}));assert.equal(formStyle.radius,'10px');assert.equal(formStyle.appearance,formStyle.enhanced?'base-select':'none');assert.equal(await page.locator('#profileSelect').evaluate(e=>getComputedStyle(e).colorScheme),'dark');assert.match(await page.locator('#protocolGuideNote').textContent(),/publishes real content/);assert.equal(await page.locator('#protocolHealth').getByText('PolarisPostRootQuery',{exact:true}).count(),0);
    await layout();
    await page.screenshot({path:'test-screenshots/protocol-center-'+width+'.png'});
    const scrollStyle=await page.locator('#protocolCenterPage').evaluate(e=>{const s=getComputedStyle(e);const webkit=CSS.supports('selector(::-webkit-scrollbar)');return {webkit,width:s.scrollbarWidth,thumb:s.getPropertyValue('--scroll-thumb').trim(),size:webkit?getComputedStyle(e,'::-webkit-scrollbar').width:null}});assert.ok(scrollStyle.thumb);assert.ok(['auto','thin'].includes(scrollStyle.width));if(scrollStyle.webkit)assert.equal(scrollStyle.size,'8px');
    await navigate('settings');
    const hostField=page.locator('#setHost');
    await hostField.waitFor({state:'visible'});
    const hostStyle=await hostField.evaluate(e=>{const s=getComputedStyle(e);return {appearance:s.appearance,display:s.display,align:s.alignItems,height:e.getBoundingClientRect().height,arrow:s.appearance==='base-select'?getComputedStyle(e,'::picker-icon').width:null}});
    if(hostStyle.appearance==='base-select'){assert.equal(hostStyle.display,'flex');assert.equal(hostStyle.align,'center');assert.equal(hostStyle.arrow,'16px');assert.ok(hostStyle.height<=48,'Host dropdown should fit one row');}
    await navigate('opsPage');
    await page.locator('#opsPage').waitFor({state:'visible'});
    await page.locator('#opsMetrics .diag-cell').first().waitFor();
    await page.locator('#keyRows .eventrow').first().waitFor();
    await layout();
    await page.screenshot({path:'test-screenshots/operations-'+width+'.png'});
    await page.locator('#opsOpenAlerts').click();
    await page.locator('#alertsDialog').waitFor({state:'visible'});
    await page.locator('#alertResult').filter({hasText:'1 observed incident'}).waitFor();assert.equal(await page.locator('#noticePanel').isVisible(),false);await page.locator('#alertActivityTab').click();await page.locator('#noticePanel').waitFor({state:'visible'});await page.locator('#alertIncidentTab').click();await page.locator('#alertResult').filter({hasText:'1 observed incident'}).waitFor();
    await page.locator('#alertResolved').click();assert.equal(await page.locator('#alertResolved').getAttribute('aria-pressed'),'true');assert.equal(await page.locator('#alertsDialog .alert-filter').evaluate(e=>getComputedStyle(e).justifyContent),'flex-start');
    await page.locator('#alertHistory').filter({hasText:'Protocol incompatibility'}).waitFor();
    await page.locator('#alertHistory summary').click();
    await page.locator('#alertHistory pre').filter({hasText:'DGW'}).waitFor();
    await page.screenshot({path:'test-screenshots/alerts-'+width+'.png'});
    await page.locator('#alertHistory button').click();
    await page.locator('#doctorPage').waitFor({state:'visible'});
    assert.ok((await page.locator('#doctorQuestion').inputValue()).includes('PROTOCOL_INCOMPATIBLE'));
    assert.equal(await page.locator('#doctorConsent').isChecked(),false);
    await navigate('opsPage');
    await page.locator('#opsDays').selectOption('30');
    await page.locator('#opsStats .diag-cell').first().waitFor();
    await page.locator('#hostingDomain').fill('gateway.example.test');await page.locator('#hostingPlan').click();await page.locator('#hostingInstructions').filter({hasText:'APP_PUBLIC_URL=https://gateway.example.test'}).waitFor();await layout();
   }
  }
  await page.locator('#threadList .chatrow').first().click();
  await page.locator('#messageList .bubble').first().waitFor();
  await page.locator('#messageList').getByRole('button',{name:'View shared content'}).click();
  await page.locator('#sharedSocialItems .social-external-link').waitFor();
  const sharedTitle=await page.locator('#sharedSocialItems .social-content-title').boundingBox(),sharedLink=await page.locator('#sharedSocialItems .social-external-link').boundingBox();assert.ok(sharedLink.y>=sharedTitle.y+sharedTitle.height+6,'shared link must not touch title');
  await page.screenshot({path:'test-screenshots/shared-content-'+width+'.png'});
  // Keep the detached media reference: merely removing it or hiding the dialog is insufficient.
  const playing=await page.locator('#sharedSocialItems audio').elementHandle();
  await playing.evaluate(async m=>{await m.play();if(m.paused)throw Error('fixture did not start playback')});
  await page.locator('#sharedSocialClose').click();
  assert.equal(await playing.evaluate(m=>m.paused&&!m.hasAttribute('src')),true,'close must pause and release media');
  assert.equal(await page.locator('#sharedSocialItems audio,#sharedSocialItems video').count(),0);
  await page.locator('#messageList').getByRole('button',{name:'View shared content'}).click();
  const escapePlaying=await page.locator('#sharedSocialItems audio').elementHandle();
  await escapePlaying.evaluate(async m=>{await m.play();if(m.paused)throw Error('fixture did not start playback')});
  await page.keyboard.press('Escape');
  assert.equal(await escapePlaying.evaluate(m=>m.paused&&!m.hasAttribute('src')),true,'Escape must stop playback');
  assert.equal(await page.locator('#sharedSocialDialog').evaluate(e=>e.open),false);
  await playing.dispose();await escapePlaying.dispose();
  await page.locator('#syncState').filter({hasText:'Live sync · active'}).waitFor({state:'attached'});
  const marker='Incoming live '+width;
  feed.push({cursor:String(feed.length+1),event:{id:'live-'+width,account_id:'1',event:'message.received',timestamp:new Date().toISOString(),data:{thread_fbid:thread.thread_fbid,message_id:'mid.live'+width,sender_id:'2',text:marker,timestamp_ms:Date.now(),content_type:'text'}}});
  await page.locator('#messageList .bubble').filter({hasText:marker}).waitFor({timeout:8000});
  await page.locator('#threadList .preview').filter({hasText:marker}).waitFor({state:'attached',timeout:8000});
  if(width===1440){
   await page.locator('#attachment').setInputFiles({name:'fixture.gif',mimeType:'image/gif',buffer:Buffer.from('GIF89a')});await page.locator('#message').fill('Accompanying text');await page.locator('#send').click();
   await page.locator('#chatNotice').filter({hasText:'Attachment and text sent'}).waitFor({timeout:8000});assert.deepEqual(sends.map(x=>x.path),['/send/media','/send/message']);assert.ok(sends[1].body.includes('Accompanying text'));assert.equal(await page.locator('#attachmentBar').isVisible(),false);assert.equal(await page.locator('#message').inputValue(),'');
   rejectText=true;await page.locator('#attachment').setInputFiles({name:'second.gif',mimeType:'image/gif',buffer:Buffer.from('GIF89a')});await page.locator('#message').fill('Keep this draft');await page.locator('#send').click();
   await page.locator('#chatNotice').filter({hasText:'Attachment sent. Text not confirmed'}).waitFor({timeout:8000});assert.equal(await page.locator('#attachmentBar').isVisible(),false);assert.equal(await page.locator('#message').inputValue(),'Keep this draft');rejectText=false;await page.locator('#message').fill('');
  }
  await layout();
  await page.locator('#chatTools summary').click();
  await page.locator('#nativeShare').waitFor({state:'visible'});
  await page.locator('#chatTools summary').click();
  await page.screenshot({path:'test-screenshots/inbox-'+width+'.png'});
  await page.locator('#attachment').setInputFiles({name:'fixture.gif',mimeType:'image/gif',buffer:Buffer.from('GIF89a')});await page.locator('#attachmentBar').waitFor({state:'visible'});await layout();await page.screenshot({path:'test-screenshots/composer-'+width+'.png'});await page.locator('#clearAttachment').click();
  await layout();
  await page.screenshot({path:'test-screenshots/inbox-final-'+width+'.png'});
  assert.deepEqual(errors,[],'runtime JavaScript errors at '+width);
  await page.close();
 }
 console.log('Responsive dashboard fixture passed at five viewport sizes');
}finally{await browser.close();await new Promise(r=>server.close(r))}
