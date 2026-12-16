const assert=require('assert'),fs=require('fs'),vm=require('vm'),{performance}=require('perf_hooks');
for(const file of ['index.html','index_en.html']){
 const extract=h=>h.slice(h.indexOf('const dFingerprint='),h.indexOf('async function dLoad('));
 const old=vm.runInNewContext("const dFingerprint=r=>JSON.stringify([r.name,r.dir,r.size,r.modified]);\nfunction dSame(a,b){if(a.length!==b.length)return false;let sorted=b.map(dFingerprint).sort();return a.map(dFingerprint).sort().every((x,i)=>x===sorted[i])}\nfunction dReconcile(p,rows){let previous=new Map(p.rows.map(r=>[r.name,dFingerprint(r)])),next=new Map(rows.map(r=>[r.name,dFingerprint(r)]));let removed=0;for(let n of p.selected)if(previous.get(n)!==next.get(n)||!next.has(n)){p.selected.delete(n);removed++}return removed}\n"+';({dSame,dReconcile})');
 const cur=vm.runInNewContext(extract(fs.readFileSync(file,'utf8'))+';({dSame,dReconcile})');
 const a=Array.from({length:10000},(_,i)=>({name:'file-'+i,dir:false,size:i,modified:'2026-01-01'})), b=a.map(x=>({...x}));
 for(const fn of [old,cur]){assert(fn.dSame(a,b));assert(fn.dSame(a,[...b].reverse()));assert(!fn.dSame(a,b.slice(1)));let p={rows:a,selected:new Set(['file-1','file-2','file-3'])};const changed=b.filter(x=>x.name!=='file-2').map(x=>x.name==='file-3'?{...x,size:999}:x);assert.equal(fn.dReconcile(p,changed),2);assert.deepEqual([...p.selected],['file-1']);}
 const bench=fn=>{let values=[];for(let i=0;i<25;i++){let p={rows:a,selected:new Set(['file-1','file-2'])};let t=performance.now();assert(fn.dSame(a,b));assert.equal(fn.dReconcile(p,b),0);values.push(performance.now()-t)}return values.sort((a,b)=>a-b)[12]};
 console.log(file,'10k rows unchanged median ms RC21',bench(old).toFixed(3),'RC22',bench(cur).toFixed(3));
}
