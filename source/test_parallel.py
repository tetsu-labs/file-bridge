"""Concurrent independent uploads; simulate lost chunk response and resume."""
import hashlib,http.client,json,os,pathlib,re,subprocess,sys,tempfile,urllib.parse,time
from concurrent.futures import ThreadPoolExecutor
with tempfile.TemporaryDirectory() as td:
 root=pathlib.Path(td)/'files';p=subprocess.Popen([sys.argv[1],'-port','0','-dir',str(root),'-no-browser'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=dict(os.environ,XDG_CONFIG_HOME=td,APPDATA=td))
 try:
  lines=[p.stdout.readline() for _ in range(4)];port=int(re.search(r'127\.0\.0\.1:(\d+)',lines[1])[1]);cookie=''
  def req(route,body=b'',expected=200):
   c=http.client.HTTPConnection('127.0.0.1',port,timeout=30);c.request('POST',route,body,{'X-IFB-Request':'1','Cookie':cookie,'Content-Type':'application/json' if route=='/api/login' else 'application/octet-stream'});r=c.getresponse();data=r.read();assert r.status==expected,(r.status,data);token=r.getheader('Set-Cookie');c.close();return json.loads(data),token
  _,token=req('/api/login',json.dumps({'code':lines[2].split(': ')[1].strip()}).encode());cookie=token.split(';')[0]
  files=[(f'parallel-{i}.bin',os.urandom(5*1024*1024+17+i)) for i in range(8)]
  def send(item):
   name,data=item;digest=hashlib.sha256(data).hexdigest();base=dict(name=name,size=len(data),sha256=digest,path='')
   def call(op,body=b'',expected=200,**kw):return req('/api/resume?'+urllib.parse.urlencode(dict(base,op=op,**kw)),body,expected)[0]
   assert call('status')['offset']==0
   chunk=4*1024*1024;first=data[:chunk];call('chunk',first,offset=0,chunkHash=hashlib.sha256(first).hexdigest())
   # Response lost: client queries status instead of repeating blindly.
   offset=call('status')['offset'];assert offset==len(first)
   call('chunk',first,409,offset=0,chunkHash=hashlib.sha256(first).hexdigest())
   last=data[offset:];call('chunk',last,offset=offset,chunkHash=hashlib.sha256(last).hexdigest());assert call('finish')['sha256']==digest;assert (root/name).read_bytes()==data
  for workers in (1,2,3):
   batch=[(f'w{workers}-{name}',data) for name,data in files];t=time.perf_counter()
   with ThreadPoolExecutor(max_workers=workers) as ex:list(ex.map(send,batch))
   print(f'PASS: {workers} worker(s), 8 files, {sum(len(d) for _,d in batch)/1024**2:.2f} MiB, {time.perf_counter()-t:.3f}s (loopback; not Wi-Fi benchmark)')
 finally:p.terminate();p.wait(timeout=10)
