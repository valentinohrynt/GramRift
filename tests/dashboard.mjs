import {readFileSync} from 'node:fs';
import vm from 'node:vm';
import assert from 'node:assert/strict';
const html=readFileSync(new URL('../cmd/gramrift/index.html',import.meta.url),'utf8');
const script=html.match(/<script>([\s\S]*?)<\/script>/)[1];
new vm.Script(script);
const ctx=vm.createContext({});
vm.runInContext(script.split('// END protocol adapters')[0]+'\n globalThis.parseThreads=parseThreads;globalThis.readMessages=readMessages;',ctx);
const t={thread_id:'100000000000000000000000000000000000001',thread_fbid:'1000000000000001',thread_key:'10000000000000001',thread_title:'Sample',viewer_id:'1',users:[{pk:'1',username:'me'},{pk:'2',username:'friend'}],slide_messages:{edges:[{node:{message_id:'m2',timestamp_ms:'2000',sender:{igid:'1'},text_body:'Hi'}},{node:{message_id:'m1',timestamp_ms:'1000',sender:{igid:'2'},content:{text_body:'Hello'}}}]}};
const result=ctx.parseThreads({threads_by_folder:{edges:[{node:{as_ig_direct_thread:t}}]}},'1');
assert.equal(result.length,1);
assert.equal(result[0].sendId,t.thread_id);
assert.equal(result[0].key,t.thread_key);
assert.equal(result[0].messages[0].text,'Hello');
assert.equal(result[0].messages[1].own,true);
assert.equal(ctx.parseThreads({threads_by_folder:{edges:[]}},'1').length,0);
assert.throws(()=>ctx.parseThreads({},'1'));
assert.equal(ctx.parseThreads({threads_by_folder:{edges:[{node:{as_ig_direct_thread:{...t,thread_id:1e30}}}]}},'1')[0].sendId,t.thread_fbid);
console.log('Dashboard parser and script syntax passed');

const ids=[...html.matchAll(/\bid="([^"]+)"/g)].map(m=>m[1]);assert.equal(new Set(ids).size,ids.length,'duplicate UI IDs');for(const [,name] of script.matchAll(/\bel\('([^']+)'\)/g))assert.ok(ids.includes(name),'missing UI element '+name);

assert.equal(ctx.readMessages({items:[{message_id:'mid.test',text:'test',is_edited:true}]},'1')[0].edited,true);

const older=ctx.readMessages({items:[{message_id:'mid.old',content:{__typename:'SlideMessageXMAContent'}}]},'1','old-page')[0];assert.equal(older.shared,true);assert.equal(older.sourceCursor,'old-page');

vm.runInContext(script.slice(script.indexOf('function mergeMessageArray('),script.indexOf('function mergeMessages('))+'\nglobalThis.mergeMessageArray=mergeMessageArray;',ctx);
const sent={id:'mid.sent',itemID:'77',uid:'1',own:true,ownershipRank:4,text:'sent',ts:1,sparse:true};
const stale=ctx.readMessages({items:[{message_id:'mid.sent',item_id:'77',sender:{igid:'99'},text:'sent',timestamp_ms:'1'}]},'1')[0];
assert.equal(ctx.mergeMessageArray([sent],[stale])[0].own,true,'snapshot must not reverse acknowledged own message');
assert.equal(ctx.mergeMessageArray([stale],[sent])[0].own,true,'send confirmation must correct stale snapshot');
const known=ctx.readMessages({items:[{message_id:'mid.remote',sender_id:'1',is_from_me:true,text:'other device'}]},'1')[0];
assert.equal(ctx.mergeMessageArray([known],[{...known,own:false,ownershipRank:0,sparse:true}])[0].own,true,'sparse event cannot reverse explicit sender direction');
assert.equal(ctx.readMessages({items:[{message_id:'mid.in',sender_id:'2',text:'incoming'}]},'1')[0].own,false);
assert.equal(ctx.mergeMessageArray([sent],[{...stale,id:'77'}]).length,1,'item aliases must deduplicate');
