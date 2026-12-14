"""Local TLS test using temporary self-signed certificate trusted only by test client."""
import tempfile, subprocess, os, ssl, http.client, json, re, sys, pathlib
with tempfile.TemporaryDirectory() as td:
    d=pathlib.Path(td); cert=d/'cert.pem'; key=d/'key.pem'
    subprocess.run(['openssl','req','-x509','-newkey','rsa:2048','-nodes','-days','1','-subj','/CN=localhost','-addext','subjectAltName=IP:127.0.0.1,DNS:localhost','-keyout',str(key),'-out',str(cert)],check=True,stdout=subprocess.DEVNULL,stderr=subprocess.DEVNULL)
    p=subprocess.Popen([sys.argv[1],'-port','0','-dir',str(d/'files'),'-no-browser','-tls-cert',str(cert),'-tls-key',str(key)],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=dict(os.environ,XDG_CONFIG_HOME=td,APPDATA=td))
    try:
        lines=[p.stdout.readline() for _ in range(4)]; port=int(re.search(r'https://127\.0\.0\.1:(\d+)',lines[1])[1]); code=lines[2].split(': ')[1].strip()
        ctx=ssl.create_default_context(cafile=str(cert)); c=http.client.HTTPSConnection('127.0.0.1',port,context=ctx,timeout=10)
        c.request('POST','/api/login',json.dumps({'code':code}),{'X-IFB-Request':'1','Content-Type':'application/json','Origin':f'https://127.0.0.1:{port}'})
        r=c.getresponse(); cookie=r.getheader('Set-Cookie'); assert r.status==200 and 'Secure' in cookie; r.read(); c.close()
        c=http.client.HTTPSConnection('127.0.0.1',port,context=ctx,timeout=10); c.request('GET','/api/info',headers={'Cookie':cookie.split(';')[0]});r=c.getresponse();info=json.loads(r.read());assert r.status==200 and all(x.startswith('https://') for x in info['urls']);c.close()
        print('PASS: verified TLS handshake, HTTPS login, secure cookie, HTTPS connection URLs')
    finally: p.terminate();p.wait(timeout=5)
