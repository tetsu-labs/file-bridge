import hashlib, http.client, json, os, pathlib, re, subprocess, sys, tempfile, urllib.parse
with tempfile.TemporaryDirectory() as td:
 root=pathlib.Path(td)/'files'; env=dict(os.environ,XDG_CONFIG_HOME=td,APPDATA=td); p=None
 def start():
  global p,port,cookie
  p=subprocess.Popen([sys.argv[1],'-port','0','-dir',str(root),'-no-browser'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=env)
  lines=[p.stdout.readline() for _ in range(4)];port=int(re.search(r'127\.0\.0\.1:(\d+)',lines[1])[1]);cookie='';req('/api/login',json.dumps({'code':lines[2].split(': ')[1].strip()}).encode())
 def req(path,body=b'',expected=200):
  global cookie
  c=http.client.HTTPConnection('127.0.0.1',port,timeout=20);c.request('POST',path,body,{'X-IFB-Request':'1','Cookie':cookie});r=c.getresponse();data=r.read();assert r.status==expected,(r.status,data);cookie=(r.getheader('Set-Cookie') or cookie).split(';')[0];c.close();return json.loads(data)
 data=os.urandom(5*1024*1024+17); digest=hashlib.sha256(data).hexdigest(); base=dict(name='test.bin',size=len(data),sha256=digest,path='')
 def call(op,body=b'',expected=200,**kw):return req('/api/resume?'+urllib.parse.urlencode(dict(base,op=op,**kw)),body,expected)
 try:
  start();assert call('status')['offset']==0; a=data[:4*1024*1024];b=data[len(a):];assert call('chunk',a,offset=0,chunkHash=hashlib.sha256(a).hexdigest())['offset']==len(a);call('chunk',b,422,offset=len(a),chunkHash='0'*64);call('finish',expected=409);assert not (root/'test.bin').exists();p.terminate();p.wait();start();assert call('status')['offset']==len(a);call('chunk',b,409,offset=0,chunkHash=hashlib.sha256(b).hexdigest());call('chunk',b,offset=len(a),chunkHash=hashlib.sha256(b).hexdigest());assert call('finish')['sha256']==digest;assert (root/'test.bin').read_bytes()==data
  base.update(name='bad.bin',size=3,sha256='0'*64);call('chunk',b'abc',offset=0,chunkHash=hashlib.sha256(b'abc').hexdigest());call('finish',expected=422);assert not (root/'bad.bin').exists();call('discard');assert call('status')['offset']==0
  base.update(name='empty.bin',size=0,sha256=hashlib.sha256(b'').hexdigest());call('finish');assert (root/'empty.bin').stat().st_size==0
  print('PASS: persistent resume, offset conflict, chunk hash, full hash, discard, empty file')
 finally:
  if p:p.terminate();p.wait()
