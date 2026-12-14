import http.client,json,os,pathlib,re,subprocess,sys,tempfile,zipfile,struct,zlib
with tempfile.TemporaryDirectory() as td:
 root=pathlib.Path(td)/'received';p=subprocess.Popen([sys.argv[1],'-port','0','-dir',str(root),'-no-browser'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=dict(os.environ,XDG_CONFIG_HOME=td,APPDATA=td))
 try:
  lines=[p.stdout.readline() for _ in range(4)];port=int(re.search(r'127\.0\.0\.1:(\d+)',lines[1])[1]);code=lines[2].split(': ')[1].strip();cookie=''
  def req(path,data,status=200):
   global cookie
   c=http.client.HTTPConnection('127.0.0.1',port,timeout=10);c.request('POST','/api/'+path,json.dumps(data),{'Content-Type':'application/json','X-IFB-Request':'1','Cookie':cookie});r=c.getresponse();b=r.read();assert r.status==status,(r.status,b);cookie=(r.getheader('Set-Cookie') or cookie).split(';')[0];c.close();return json.loads(b)
  req('extract',{'path':'ok.zip'},401);req('login',{'code':code})
  with zipfile.ZipFile(root/'ok.zip','w') as z:z.writestr('日本語/a.txt',b'hello');z.writestr('empty/',b'')
  for _ in range(2):
   n=req('extract',{'path':'ok.zip'})['name'];assert (root/n/'日本語/a.txt').read_bytes()==b'hello';assert (root/n/'empty').is_dir()
  for name in ['../escape','/absolute','C:/bad','a\\b','CON','a/.ifb-upload-x']:
   with zipfile.ZipFile(root/'bad.zip','w') as z:z.writestr(name,b'bad')
   req('extract',{'path':'bad.zip'},400)
  with zipfile.ZipFile(root/'bad.zip','w') as z:
   f=zipfile.ZipInfo('link');f.create_system=3;f.external_attr=0o120777<<16;z.writestr(f,'../outside')
  req('extract',{'path':'bad.zip'},400)
  with zipfile.ZipFile(root/'bad.zip','w') as z:z.writestr('file',b'x');z.writestr('file/child',b'x')
  req('extract',{'path':'bad.zip'},400);assert not (root/'bad_extracted').exists();assert not list(root.glob('.ifb-upload-*'))
  def chunk(t,b):return struct.pack('>I',len(b))+t+b+struct.pack('>I',zlib.crc32(t+b)&0xffffffff)
  png=b'\x89PNG\r\n\x1a\n'+chunk(b'IHDR',struct.pack('>IIBBBBB',800,400,8,2,0,0,0))+chunk(b'IDAT',zlib.compress((b'\0'+b'\xff\0\0'*800)*400))+chunk(b'IEND',b'');(root/'pic.png').write_bytes(png)
  for _ in range(2):
   j=req('convert',{'path':'pic.png','edge':200,'quality':85});assert (j['width'],j['height'])==(200,100);b=(root/j['name']).read_bytes();i=b.index(b'\xff\xc0');assert struct.unpack('>HH',b[i+5:i+9])==(100,200)
  assert (root/'pic.png').read_bytes()==png
  req('convert',{'path':'pic.png','edge':99999,'quality':85},400);req('convert',{'path':'../pic.png','edge':200,'quality':85},404)
  print('PASS: authentication, ZIP extraction, duplicates, traversal, symlink rejection, rollback, JPEG resize, original preservation, input bounds')
 finally:p.terminate();p.wait(timeout=5)
