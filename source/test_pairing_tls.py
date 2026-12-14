"""Real generated TLS handshake, pairing rotation, per-session revocation."""
import http.client, json, os, pathlib, re, ssl, subprocess, sys, tempfile
with tempfile.TemporaryDirectory() as td:
    env=dict(os.environ,XDG_CONFIG_HOME=td,APPDATA=td)
    subprocess.run([sys.argv[1],'-setup-https'],env=env,check=True,capture_output=True)
    config=pathlib.Path(td)/'iPhoneFileBridge'/'tls'
    assert (config/'root.cer').exists()
    ctx=ssl.create_default_context(cafile=str(config/'root.pem'))
    p=subprocess.Popen([sys.argv[1],'-https','-port','0','-dir',str(pathlib.Path(td)/'received'),'-no-browser'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=env)
    try:
        lines=[p.stdout.readline() for _ in range(4)];port=int(re.search(r'https://127\.0\.0\.1:(\d+)',lines[1])[1]);code=lines[2].split(': ')[1].strip()
        def req(path, data=None, cookie='', expected=200):
            c=http.client.HTTPSConnection('127.0.0.1',port,context=ctx,timeout=10)
            h={'Cookie':cookie,'X-IFB-Request':'1','Content-Type':'application/json'}
            c.request('GET' if data is None else 'POST',path,None if data is None else json.dumps(data),h)
            r=c.getresponse();b=r.read();assert r.status==expected,(path,r.status,b);new=r.getheader('Set-Cookie','');c.close();return json.loads(b),new
        _,a=req('/api/login',{'code':code});assert 'Secure' in a;a=a.split(';')[0]
        _,b=req('/api/login',{'code':code});b=b.split(';')[0]
        new,_=req('/api/pairing',{'action':'rotate'},a);assert new['code']!=code
        req('/api/login',{'code':code},expected=401)
        sessions,_=req('/api/sessions',cookie=a);other=[s for s in sessions if not s['current']];assert len(other)==1
        req('/api/sessions',{'id':other[0]['id']},a);req('/api/info',cookie=b,expected=401)
        req('/api/info',cookie=a);req('/api/logout',{},a);req('/api/info',cookie=a,expected=401)
        print('PASS: generated trusted TLS handshake, Secure cookie, code rotation, independent session revocation, logout')
    finally:p.terminate();p.wait(timeout=10)
