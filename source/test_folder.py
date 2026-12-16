"""End-to-end folder upload, deduplication, resume and capacity checks."""
import hashlib,http.client,json,os,pathlib,re,subprocess,sys,tempfile,urllib.parse
with tempfile.TemporaryDirectory() as td:
 root=pathlib.Path(td)/'received';p=subprocess.Popen([sys.argv[1],'-port','0','-dir',str(root),'-no-browser'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=dict(os.environ,XDG_CONFIG_HOME=td,APPDATA=td))
 try:
  lines=[p.stdout.readline() for _ in range(4)];port=int(re.search(r'127\.0\.0\.1:(\d+)',lines[1])[1]);cookie=''
  def req(route,body=b'',expected=200):
   global cookie
   c=http.client.HTTPConnection('127.0.0.1',port,timeout=30);c.request('POST',route,body,{'X-IFB-Request':'1','Cookie':cookie,'Content-Type':'application/json' if route=='/api/login' else 'application/octet-stream'});r=c.getresponse();data=r.read();assert r.status==expected,(r.status,data);cookie=(r.getheader('Set-Cookie') or cookie).split(';')[0];c.close();return json.loads(data)
  req('/api/login',json.dumps({'code':lines[2].split(': ')[1].strip()}).encode())
  data=b'hello';digest=hashlib.sha256(data).hexdigest();base=dict(name='資料.txt',size=len(data),sha256=digest,path='',subdir='写真/2026/12',skip=1)
  def call(op,body=b'',expected=200,**kw):return req('/api/resume?'+urllib.parse.urlencode(dict(base,op=op)|kw),body,expected)
  v=call('status');assert v['offset']==0 and v['spaceKnown'] and v['availableBytes']>0
  for offset,part in [(0,b'he'),(2,b'llo')]:
   assert call('chunk',part,offset=offset,chunkHash=hashlib.sha256(part).hexdigest())['offset']==offset+len(part)
   assert call('status')['offset']==offset+len(part)
  assert call('finish')['sha256']==digest
  f=root/'写真'/'2026'/'12'/'資料.txt';assert f.read_bytes()==data
  assert call('status')['skipped'];assert len(list(f.parent.iterdir()))==1
  assert not call('status',skip=0).get('skipped');assert not call('status',name='other.txt').get('skipped')
  call('status',expected=400,subdir='new/../escape');assert not (root/'new').exists()
  f.write_bytes(b'world');assert not call('status').get('skipped');call('chunk',data,offset=0,chunkHash=digest);assert call('finish')['name']=='資料 (1).txt';assert f.read_bytes()==b'world'
  free=call('status',name='new.txt')['availableBytes'];capacity_test=False
  if free<20*1024**3:
   call('status',expected=507,name='too-big.bin',size=free+1);capacity_test=True
  print('PASS: folder hierarchy, partial resume, verified dedup, opt-out, no cross-name dedup, same-size different content, traversal, free-space reporting; capacity rejection:', 'PASS' if capacity_test else 'SKIP (disk free exceeds upload limit)')
 finally:p.terminate();p.wait(timeout=10)
