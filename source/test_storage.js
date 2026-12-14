const fs=require('fs'),vm=require('vm'),assert=require('assert');
for(const file of ['index.html','index_en.html']){
 const html=fs.readFileSync(__dirname+'/'+file,'utf8');
 const code=html.slice(html.indexOf('const STORAGE_HOME='),html.indexOf('function dmsg('));
 const ctx={shareList:[{name:'shared',readOnly:false}],q:x=>new URLSearchParams(x).toString(),assert};
 vm.runInNewContext(code+`assert.equal(dp[0].share,STORAGE_HOME);assert.equal(dp[1].share,'');assert(dro(dp[0]));assert(!dro(dp[1]));assert(!dro({share:'shared'}));assert(dro({share:'missing'}));`,ctx);
 assert(html.includes('/api/storage'));assert(html.includes('dStoragePanel'));
}
console.log('PASS: both languages initialize storage left, transfer right; home cannot be a write destination');
