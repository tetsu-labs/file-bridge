"""Linux process soak / idle measurement, isolated temporary files. --seconds 86400 for 24h.
RSS is process resident memory, not Go heap; samples are not proof of no leaks.
"""
import argparse, collections, concurrent.futures, http.client, json, os, pathlib, re, subprocess, tempfile, time, statistics
p=argparse.ArgumentParser();p.add_argument('exe');p.add_argument('--seconds',type=int,default=60);p.add_argument('--idle',type=int,default=5);args=p.parse_args()
assert args.seconds>0 and args.idle>0
with tempfile.TemporaryDirectory(prefix='ifb-rc2-') as td:
 root=pathlib.Path(td)/'files'; start=time.monotonic(); proc=subprocess.Popen([str(pathlib.Path(args.exe).resolve()),'-port','0','-dir',str(root),'-no-browser'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=dict(os.environ,XDG_CONFIG_HOME=td,APPDATA=td))
 try:
  lines=[proc.stdout.readline() for _ in range(4)];port=int(re.search(r'127\.0\.0\.1:(\d+)',lines[1])[1]);cookie=''
  for line in proc.stdout:
   if line.startswith('Windows-only recovery code (localhost): '):
    admin=line.split(': ',1)[1].strip();break
  else: raise RuntimeError('admin code unavailable')
  def req(path,body=None):
   c=http.client.HTTPConnection('127.0.0.1',port,timeout=10)
   try:
    c.request('POST' if body is not None else 'GET',path,body,{'X-IFB-Request':'1','Cookie':cookie});r=c.getresponse();data=r.read();assert r.status==200,(r.status,path,data[:300]);return json.loads(data),r.getheader('Set-Cookie')
   finally:c.close()
  _,token=req('/api/login',json.dumps({'code':admin}));cookie=token.split(';')[0];print(f'process launch + login {time.monotonic()-start:.3f}s',flush=True)
  for i in range(100): (root/f'{i}.txt').write_text('test')
  def sample():
   stat=pathlib.Path(f'/proc/{proc.pid}/stat').read_text().rsplit(')',1)[1].split();rss=int(stat[21])*os.sysconf('SC_PAGE_SIZE')/1048576;cpu=(int(stat[11])+int(stat[12]))/os.sysconf('SC_CLK_TCK');return time.monotonic(),rss,cpu
  a=sample();time.sleep(args.idle);b=sample();print(f'idle RSS {b[1]:.2f} MiB; CPU {(b[2]-a[2])/(b[0]-a[0])*100:.2f}% of one core',flush=True)
  def work(_):
   t=time.monotonic();req('/api/list');req('/api/usage');req('/api/search?name=1.txt');return time.monotonic()-t
  end=time.monotonic()+args.seconds; peak=0;times=collections.deque(maxlen=10000);count=0; begin=sample(); renew=time.monotonic()+3600
  with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:
   while time.monotonic()<end:
    if time.monotonic()>=renew:
     _,token=req('/api/login',json.dumps({'code':admin}));cookie=token.split(';')[0];renew=time.monotonic()+3600
    # usage API only permits one analysis at a time; use concurrent list + sequential analysis.
    t=time.monotonic();list(pool.map(lambda _:req('/api/list'),range(3)));req('/api/usage');req('/api/search?name=1.txt');times.append(time.monotonic()-t);count+=5;peak=max(peak,sample()[1]);time.sleep(.05)
  last=sample();assert all((root/f'{i}.txt').read_text()=='test' for i in range(100));assert len(list(root.iterdir()))==100
  print(f'PASS {count} requests, elapsed {last[0]-begin[0]:.2f}s; RSS first/last/peak {begin[1]:.2f}/{last[1]:.2f}/{peak:.2f} MiB; CPU {(last[2]-begin[2])/(last[0]-begin[0])*100:.2f}%; recent batch median {statistics.median(times)*1000:.2f}ms; fixture unchanged',flush=True)
 finally:proc.terminate();proc.wait(timeout=10);proc.stdout.close()
