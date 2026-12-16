"""Integration test: requires Poppler, Tesseract eng, FFmpeg and Pillow for fixtures."""
import http.client,json,os,pathlib,re,subprocess,sys,tempfile,hashlib
from PIL import Image,ImageDraw,ImageFont
with tempfile.TemporaryDirectory() as td:
 root=pathlib.Path(td)/'received';p=subprocess.Popen([sys.argv[1],'-port','0','-dir',str(root),'-no-browser'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=dict(os.environ,XDG_CONFIG_HOME=td,APPDATA=td))
 try:
  lines=[p.stdout.readline() for _ in range(4)];port=int(re.search(r'127\.0\.0\.1:(\d+)',lines[1])[1]);code=lines[2].split(': ')[1].strip();cookie=''
  def req(path,data=None,status=200):
   global cookie
   c=http.client.HTTPConnection('127.0.0.1',port,timeout=90);c.request('POST' if data is not None else 'GET','/api/'+path,json.dumps(data) if data is not None else None,{'Content-Type':'application/json','X-IFB-Request':'1','Cookie':cookie});r=c.getresponse();b=r.read();assert r.status==status,(r.status,b);cookie=(r.getheader('Set-Cookie') or cookie).split(';')[0];c.close();return json.loads(b)
  req('process-info',status=401);req('login',{'code':code});assert all(req('process-info').values())
  for n in ['a.pdf','b.pdf']:Image.new('RGB',(100,100),'white').save(root/n)
  im=Image.new('RGB',(800,180),'white');ImageDraw.Draw(im).text((20,20),'FILE BRIDGE TEST',font=ImageFont.truetype('DejaVuSans.ttf',48),fill='black');im.save(root/'text.png')
  subprocess.run(['ffmpeg','-v','error','-f','lavfi','-i','color=c=red:s=160x120:r=10','-t','1','-c:v','mpeg4',str(root/'clip.mov')],check=True)
  original={f.name:hashlib.sha256(f.read_bytes()).hexdigest() for f in root.iterdir() if f.is_file()}
  j=req('process',{'op':'pdf-merge','paths':['a.pdf','b.pdf']});merged=j['names'][0];assert 'Pages:           2' in subprocess.check_output(['pdfinfo',str(root/merged)],text=True)
  j=req('process',{'op':'pdf-split','paths':[merged],'first':1,'last':2});assert len(j['names'])==2
  for n in j['names']:assert 'Pages:           1' in subprocess.check_output(['pdfinfo',str(root/n)],text=True)
  j=req('process',{'op':'ocr','paths':['text.png'],'lang':'eng'});assert 'FILE BRIDGE TEST' in (root/j['names'][0]).read_text()
  j=req('process',{'op':'video','paths':['clip.mov'],'crf':23});assert 'h264' in subprocess.check_output(['ffprobe','-v','error','-show_entries','stream=codec_name','-of','csv=p=0',str(root/j['names'][0])],text=True)
  req('process',{'op':'pdf-merge','paths':['../a.pdf','b.pdf']},400);req('process',{'op':'video','paths':['clip.mov'],'crf':99},400);req('process',{'op':'pdf-split','paths':['a.pdf'],'first':1,'last':3},422)
  for n,h in original.items():assert hashlib.sha256((root/n).read_bytes()).hexdigest()==h
  assert not list(root.glob('.ifb-upload-*')); print('PASS: PDF merge/split, OCR English, MOV to H.264 MP4, authentication, path validation, failed split rollback, original hashes')
 finally:p.terminate();p.wait(timeout=5)
