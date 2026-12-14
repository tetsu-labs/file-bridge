const assert=require('assert'),fs=require('fs'),vm=require('vm');
for(const file of ['index.html','index_en.html']){
 const html=fs.readFileSync(file,'utf8'),en=file.includes('_en');
 const els=new Map();const $=id=>{if(!els.has(id))els.set(id,{});return els.get(id)};
 const dp=[{share:'',path:'photos',selected:new Set(['a.jpg']),anchor:'a.jpg'},{share:'shared',path:'backup/2026',selected:new Set(['b.jpg'])}];
 const ctx={assert,$,dp,STORAGE_HOME:'/:storage',activePane:0,busy:false,dualBusy:false,dClipboard:null,dStorageLocation:p=>JSON.parse(p.path||'null'),dWritable:p=>p.share!== 'readonly'&&p.share!=='/:storage',dDraw:()=>{}};
 const controls=html.slice(html.indexOf('function dDestinationLabel('),html.indexOf('\nasync function dLocalBatchAction('));
 const clear=html.slice(html.indexOf("$('dualClear').onclick="),html.indexOf("$('dualCopy').onclick="));
 vm.runInNewContext(controls+'\n'+clear+'\ndControls()',ctx);
 assert($('dualDestination').textContent.includes('shared / backup/2026'));assert(!$('dualClear').disabled);assert(!$('dualCopy').disabled);
 ctx.busy=true;$('dualClear').onclick();assert.equal(dp[0].selected.size,1);ctx.busy=false;$('dualClear').onclick();assert.equal(dp[0].selected.size,0);assert.equal(dp[1].selected.size,1);assert.equal(dp[0].anchor,'');vm.runInNewContext('dControls()',ctx);assert($('dualClear').disabled);assert($('dualCopy').disabled);
 dp[1].share='readonly';vm.runInNewContext('dControls()',ctx);assert($('dualDestination').textContent.includes(en?'not writable':'書き込み不可'));
 assert.equal(vm.runInNewContext("dDestinationLabel({share:STORAGE_HOME,path:'[\"C:\",\"Photos\"]'})",ctx),'C: / Photos');
 assert(/v1\.0 RC(?:21|22)/.test(html));assert(html.includes('id="dualClear"'));console.log('PASS RC21',file);
}
