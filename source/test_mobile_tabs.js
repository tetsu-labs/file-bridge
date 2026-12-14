const assert=require('assert'),fs=require('fs'),vm=require('vm');
for(const file of ['index.html','index_en.html']){
 const html=fs.readFileSync(file,'utf8'),en=file.includes('_en');
 const tabs={children:[],replaceChildren(){this.children=[]},append(b){this.children.push(b)}};
 const ctx={STORAGE_HOME:'/:storage',dp:[{share:'/:storage',path:''},{share:'',path:'photos/2026'}],activePane:0,dualBusy:false,busy:false,$:()=>tabs,dStorageLocation:p=>{try{return JSON.parse(p.path)}catch{return null}},dButton:(text,fn,disabled)=>({text,fn,disabled,setAttribute(k,v){this[k]=v}}),dDraw:()=>{},assert};
 vm.runInNewContext(html.slice(html.indexOf('function dMobileLabel('),html.indexOf('function dDraw(){'))+`dMobileTabs();assert.equal(dMobileLabel(dp[0],0),${JSON.stringify(en?'Storage':'ストレージ')});assert.equal(dMobileLabel(dp[1],1),'2026');`,ctx);
 assert.equal(tabs.children.length,2);assert.equal(tabs.children[0]['aria-pressed'],'true');tabs.children[1].fn();assert.equal(ctx.activePane,1);ctx.busy=true;tabs.children[0].fn();assert.equal(ctx.activePane,1);assert(html.includes('id="mobilePaneTabs"'));assert(html.includes('env(safe-area-inset-bottom)'));
} console.log('PASS: bilingual pane labels, active pane state, busy guard');
