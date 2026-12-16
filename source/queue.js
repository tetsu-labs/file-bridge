// Bounded file-level scheduler; jobs with identical destination names never overlap.
class TransferQueue {
 constructor(files,limit,run,changed){this.jobs=files.map((file,i)=>({file,id:i,state:'waiting',offset:0,digest:null,paused:false,cancelled:false,detail:'',finishing:false}));this.limit=limit;this.run=run;this.changed=changed;this.active=new Set();this.stopped=false;this.done=new Promise(r=>this.resolve=r)}
 start(){this.pump();return this.done}
 toggle(j){if(this.stopped||j.finishing)return;if(j.state==='waiting'){j.state='paused';j.paused=true}else if(j.state==='running'){j.paused=!j.paused}else if(j.state==='paused'){j.paused=false;j.state='waiting'}else return;this.pump()}
 cancel(){this.stopped=true;for(const j of this.jobs){if(j.finishing)continue;j.cancelled=true;if(!this.active.has(j)&&(j.state==='waiting'||j.state==='paused'))j.state='cancelled'}this.pump()}
 pump(){for(const j of this.jobs){if(this.active.size>=this.limit)break;if(this.stopped||j.state!=='waiting'||[...this.active].some(a=>a.file.name.toLowerCase()===j.file.name.toLowerCase()))continue;this.active.add(j);j.state='running';Promise.resolve().then(()=>this.run(j)).then(()=>{j.state='done'},e=>{j.detail=e.message;j.state=e.uncertain?'uncertain':j.cancelled?'cancelled':j.paused?'paused':'failed'}).finally(()=>{j.finishing=false;this.active.delete(j);this.pump()})}this.changed(this);if(!this.active.size&&!this.jobs.some(j=>j.state==='waiting'||j.state==='paused'))this.resolve(this.jobs)}
}
