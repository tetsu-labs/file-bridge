"""Opt-in large transfer test. Temporary data only. Python 3 standard library.
Usage: python test_rc23_transfer.py EXECUTABLE --mib 10240 --restarts 100
"""
import argparse, hashlib, http.client, json, os, pathlib, re, subprocess, tempfile, time, urllib.parse
p=argparse.ArgumentParser();p.add_argument('exe');p.add_argument('--mib',type=int,default=404);p.add_argument('--restarts',type=int,default=100);args=p.parse_args()
assert 4<=args.mib<=10240 and 0<=args.restarts<args.mib//4
exe=str(pathlib.Path(args.exe).resolve()); block=os.urandom(4*1024*1024); total=args.mib*1024*1024; n=(total+len(block)-1)//len(block)
def payload(i):return i.to_bytes(8,'little')+block[8:min(len(block),total-i*len(block))]
h=hashlib.sha256()
for i in range(n):h.update(payload(i))
digest=h.hexdigest()
with tempfile.TemporaryDirectory(prefix='ifb-rc23-') as td:
 root=pathlib.Path(td)/'files';env=dict(os.environ,XDG_CONFIG_HOME=td,APPDATA=td);proc=None
 def stop():
  global proc
  if proc:proc.kill();proc.wait(timeout=10);proc.stdout.close();proc=None
 def start():
  global proc,port,cookie
  proc=subprocess.Popen([exe,'-port','0','-dir',str(root),'-no-browser'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=env)
  lines=[proc.stdout.readline() for _ in range(4)];port=int(re.search(r'127\.0\.0\.1:(\d+)',lines[1])[1]);cookie=''
  for line in proc.stdout:
   if line.startswith('Windows-only recovery code (localhost): '):
    admin=line.split(': ',1)[1].strip();break
  else: raise RuntimeError('admin code unavailable')
  request('POST','/api/login',json.dumps({'code':admin}).encode())
 def request(method,path,body=None,status=200,stream=False):
  global cookie
  c=http.client.HTTPConnection('127.0.0.1',port,timeout=120)
  try:
   c.request(method,path,body,{'X-IFB-Request':'1','Cookie':cookie});r=c.getresponse();assert r.status==status,(r.status,r.read() if r.status!=status else '')
   if r.getheader('Set-Cookie'):cookie=r.getheader('Set-Cookie').split(';')[0]
   if stream:
    h=hashlib.sha256();size=0
    while True:
     b=r.read(1024*1024)
     if not b:break
     h.update(b);size+=len(b)
    return size,h.hexdigest()
   return json.loads(r.read())
  finally:c.close()
 def call(op,body=None,status=200,**kw):return request('POST','/api/resume?'+urllib.parse.urlencode(dict(name='large.bin',size=total,sha256=digest,path='',op=op,**kw)),body,status)
 try:
  t=time.monotonic();start();print(f'start/login: {time.monotonic()-t:.3f}s',flush=True);assert call('status')['offset']==0
  t=time.monotonic();cuts={n*j//(args.restarts+1) for j in range(1,args.restarts+1)}
  for i in range(n):
   off=i*len(block);b=payload(i)
   if i in cuts:
    # Send an incomplete HTTP body then disconnect. No chunk may be committed.
    url='/api/resume?'+urllib.parse.urlencode(dict(name='large.bin',size=total,sha256=digest,path='',op='chunk',offset=off,chunkHash=hashlib.sha256(b).hexdigest()))
    c=http.client.HTTPConnection('127.0.0.1',port,timeout=10);c.putrequest('POST',url);c.putheader('Cookie',cookie);c.putheader('X-IFB-Request','1');c.putheader('Content-Length',str(len(b)));c.endheaders();c.send(b[:len(b)//2]);c.close()
    assert call('status')['offset']==off
    stop();start();assert call('status')['offset']==off;assert not (root/'large.bin').exists()
   assert call('chunk',b,offset=off,chunkHash=hashlib.sha256(b).hexdigest())['offset']==off+len(b)
  assert call('finish')['sha256']==digest;elapsed=time.monotonic()-t;print(f'upload+verify: {args.mib} MiB, {elapsed:.3f}s, {args.mib/elapsed:.2f} MiB/s, {len(cuts)} disconnect/restart cycles',flush=True)
  t=time.monotonic();assert request('GET','/api/download?path=large.bin',stream=True)==(total,digest);elapsed=time.monotonic()-t;print(f'download: {elapsed:.3f}s, {args.mib/elapsed:.2f} MiB/s; SHA256 PASS',flush=True)
  with (root/'large.bin').open('rb') as f:assert hashlib.file_digest(f,'sha256').hexdigest()==digest
  print('PASS: source/server/download SHA256 identical',flush=True)
 finally:stop()
