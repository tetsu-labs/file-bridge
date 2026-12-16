import http.client, io, json, os, pathlib, re, subprocess, sys, tempfile, urllib.parse
from PIL import Image
with tempfile.TemporaryDirectory() as td:
 root=pathlib.Path(td)/'received';root.mkdir()
 fixture=pathlib.Path(td)/'source.png';Image.new('RGB',(800,400),'#bd4529').save(fixture)
 path=root/'写真.heic';subprocess.run(['heif-enc','-U','-o',str(path),str(fixture)],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
 original=path.read_bytes();(root/'photo.heif').write_bytes(original);(root/'fake.heic').write_bytes(b'MZfake');(root/'broken.heic').write_bytes(original[:32])
 p=subprocess.Popen([sys.argv[1],'-port','0','-dir',str(root),'-no-browser'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=dict(os.environ,XDG_CONFIG_HOME=td,APPDATA=td))
 try:
  lines=[p.stdout.readline() for _ in range(4)];port=int(re.search(r'127\.0\.0\.1:(\d+)',lines[1])[1]);code=lines[2].split(': ')[1].strip();cookie=''
  def req(method,route,body=None,status=200):
   global cookie
   c=http.client.HTTPConnection('127.0.0.1',port,timeout=40);h={'Cookie':cookie,'X-IFB-Request':'1'}
   if body is not None:body=json.dumps(body).encode();h['Content-Type']='application/json'
   c.request(method,'/api/'+route,body,h);r=c.getresponse();b=r.read();assert r.status==status,(route,r.status,b[:300]);cookie=(r.getheader('Set-Cookie') or cookie).split(';')[0];mime=r.getheader('Content-Type');c.close();return b,mime
  def get(route,name,**kwargs):return route+'?'+urllib.parse.urlencode(dict(path=name,**kwargs))
  req('GET',get('thumbnail',path.name),status=401);req('POST','login',{'code':code});assert json.loads(req('GET','process-info')[0])['heif']
  for name in [path.name,'photo.heif']:
   for route,size in [('thumbnail',(256,128)),('preview',(800,400))]:
    data,mime=req('GET',get(route,name));assert mime=='image/jpeg';assert Image.open(io.BytesIO(data)).size==size
   assert req('GET',get('preview',name,raw=1))[0]==original
  for i in range(2):
   j=json.loads(req('POST','convert',{'path':path.name,'edge':200,'quality':85})[0]);assert (j['width'],j['height'])==(200,100);assert Image.open(root/j['name']).size==(200,100)
  assert len(list(root.glob('*converted*.jpg')))==2
  rows=json.loads(req('POST','privacy',{'op':'strip','paths':[path.name]})[0]);assert 'output' in rows[0],rows;assert Image.open(root/rows[0]['output']).size==(800,400)
  assert path.read_bytes()==original
  for name in ['fake.heic','broken.heic']:
   req('GET',get('thumbnail',name),status=415);req('POST','convert',{'path':name,'edge':200,'quality':85},415)
  req('GET',get('thumbnail','../source.png'),status=404)
  print('PASS: uncompressed HEIF fixture thumbnail (.heic/.heif), preview, raw, conversion, collisions, privacy copy, original, invalid input, auth, traversal')
 finally:p.terminate();p.wait(timeout=10)
