"""Run on Linux/macOS/Windows with Python 3 and a built local executable.
Usage: python test_integration.py /path/to/executable
Only standard library; all test data is temporary.
"""
import http.client, json, os, pathlib, re, subprocess, sys, tempfile, urllib.parse, struct, zlib

def main():
    with tempfile.TemporaryDirectory() as td:
        root=pathlib.Path(td)/'received'; env=dict(os.environ, XDG_CONFIG_HOME=td, APPDATA=td)
        p=subprocess.Popen([sys.argv[1],'-port','0','-dir',str(root),'-no-browser'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=env)
        try:
            lines=[p.stdout.readline() for _ in range(4)]
            port=int(re.search(r'127\.0\.0\.1:(\d+)',lines[1])[1]); cookie=''
            # Localhost requires the separate administrator recovery code (RC20+).
            for line in p.stdout:
                if line.startswith('Windows-only recovery code (localhost): '):
                    code=line.split(': ',1)[1].strip()
                    break
            else:
                raise RuntimeError('Server exited before reporting localhost recovery code')
            def req(method, path, body=None, expected=200, extra=None):
                nonlocal cookie
                h={'X-IFB-Request':'1'} if method=='POST' else {}
                if cookie:h['Cookie']=cookie
                if isinstance(body,dict):body=json.dumps(body).encode();h['Content-Type']='application/json'
                h.update(extra or {})
                c=http.client.HTTPConnection('127.0.0.1',port,timeout=10); c.request(method,path,body,h); r=c.getresponse(); b=r.read()
                assert r.status==expected,(method,path,r.status,b)
                if r.getheader('Set-Cookie'):cookie=r.getheader('Set-Cookie').split(';')[0]
                c.close();return b
            def url(endpoint,**kw):return '/api/'+endpoint+'?'+urllib.parse.urlencode(kw)
            req('GET','/');req('GET','/api/list',expected=401);req('GET','/api/storage',expected=401)
            req('GET',url('thumbnail',path='image.png'),expected=401)
            req('GET',url('preview',path='image.png'),expected=401)
            req('POST','/api/login',{'code':'bad'},401)
            req('POST','/api/login',{'code':code},403,{'Origin':'http://evil.example'})
            req('POST','/api/login',{'code':code})
            info=json.loads(req('GET','/api/info')); assert info['local']
            assert isinstance(json.loads(req('GET','/api/storage'))['drives'],list)
            req('POST','/api/storage',{},405)
            req('GET','/api/storage?op=browse&drive=not-a-drive',expected=404)
            req('GET',url('qr',url='http://evil.example'),expected=400)
            if info['urls']:
                target=info['urls'][0]
                assert req('GET',url('qr',url=target)).startswith(b'\x89PNG\r\n\x1a\n')
                parsed=urllib.parse.urlsplit(target)
                c=http.client.HTTPConnection(parsed.hostname,parsed.port,timeout=10)
                c.request('GET',url('qr',url=target),headers={'Cookie':cookie})
                assert c.getresponse().status==403; c.close()
                c=http.client.HTTPConnection(parsed.hostname,parsed.port,timeout=10)
                c.request('GET','/api/storage',headers={'Cookie':cookie,'X-Forwarded-For':'127.0.0.1'})
                assert c.getresponse().status==403; c.close()
                old=cookie;cookie=''
                req('GET',url('qr',url=target),expected=401);cookie=old
            # Generate a valid 800x400 PNG without external packages.
            def chunk(tag,payload):return struct.pack('>I',len(payload))+tag+payload+struct.pack('>I',zlib.crc32(tag+payload)&0xffffffff)
            png=b'\x89PNG\r\n\x1a\n'+chunk(b'IHDR',struct.pack('>IIBBBBB',800,400,8,2,0,0,0))+chunk(b'IDAT',zlib.compress((b'\0'+b'\xff\x00\x00'*800)*400))+chunk(b'IEND',b'')
            req('POST',url('upload',path='',name='image.png'),png)
            thumb=req('GET',url('thumbnail',path='image.png'));assert thumb.startswith(b'\xff\xd8')
            # Check JPEG SOF dimensions (Go encoder emits baseline SOF0).
            i=thumb.index(b'\xff\xc0');assert struct.unpack('>HH',thumb[i+5:i+9])==(128,256)
            assert req('GET',url('preview',path='image.png'))==png
            req('POST',url('upload',path='',name='fake.jpg'),b'<html><script>alert(1)</script></html>')
            req('GET',url('preview',path='fake.jpg'),expected=415)
            req('GET',url('thumbnail',path='fake.jpg'),expected=415)
            req('GET',url('thumbnail',path='../outside.png'),expected=404)
            # Minimal EBML signature fixture verifies the streaming endpoint and byte ranges, not decoding.
            video=b'\x1a\x45\xdf\xa3'+bytes(1000)
            req('POST',url('upload',path='',name='clip.webm'),video)
            assert req('GET',url('preview',path='clip.webm'),expected=206,extra={'Range':'bytes=0-99'})==video[:100]
            req('GET',url('thumbnail',path='clip.webm'),expected=415)
            req('POST','/api/mkdir',{'path':'','name':'写真'})
            data=os.urandom(2*1024*1024)
            u=url('upload',path='写真',name='日本語.bin')
            assert json.loads(req('POST',u,data))['size']==len(data)
            assert json.loads(req('POST',u,data))['name']=='日本語 (1).bin'
            assert len(json.loads(req('GET',url('list',path='写真'))))==2
            d=url('download',path='写真/日本語.bin');assert req('GET',d)==data
            assert req('GET',d,expected=206,extra={'Range':'bytes=10-19'})==data[10:20]
            req('POST','/api/rename',{'path':'写真/日本語.bin','name':'renamed.bin'})
            req('POST','/api/delete',{'path':'写真'},409)
            req('POST','/api/delete',{'path':'写真/renamed.bin'})
            req('GET',url('download',path='../folder.txt'),expected=404)
            req('POST',url('upload',path='',name='CON.txt'),b'x',400)
            if os.name!='nt':
                (root/'link').symlink_to(pathlib.Path(td),target_is_directory=True)
                req('GET',url('list',path='link'),expected=404)
            req('POST','/api/clipboard',{'text':'日本語 https://example.org'})
            assert json.loads(req('GET','/api/clipboard'))['text']=='日本語 https://example.org'
            req('POST','/api/clipboard',{'text':'x'*16001},400)
            req('POST','/api/clipboard',{'text':''})
            req('POST',url('upload',path='',name='batch.txt'),b'hello')
            def batch(op, paths, dest='', prefix=''):
                return json.loads(req('POST','/api/batch',dict(op=op,paths=paths,dest=dest,prefix=prefix)))
            assert batch('copy',['batch.txt'],'写真')[0]['ok']
            assert batch('rename',['写真/batch.txt'],prefix='new-')[0]['ok']
            assert batch('move',['写真/new-batch.txt'])[0]['ok']
            assert not batch('delete',['../outside','写真'])[0]['ok']
            import zipfile, io
            z=json.loads(req('POST','/api/zip',dict(paths=['batch.txt','new-batch.txt'],dest='')))
            with zipfile.ZipFile(io.BytesIO(req('GET',url('download',path=z['name'])))) as archive:
                assert archive.read('batch.txt')==archive.read('new-batch.txt')==b'hello'
            assert all(x['ok'] for x in batch('delete',['batch.txt','new-batch.txt']))
            print('PASS: clipboard, batch copy/move/rename/delete, ZIP contents, invalid paths')
            req('POST','/api/root',{'root':str(pathlib.Path(td)/'new')})
            assert json.loads(req('GET','/api/list'))==[]
            print('PASS: login, CSRF, listing, upload integrity, duplicate names, range download, rename, delete, path confinement, root settings, QR access control, thumbnail dimensions, media allowlist, preview, video range')
        finally:
            p.terminate();p.wait(timeout=10)
if __name__=='__main__':main()
