"""Check both embedded language pages over HTTP and compare control IDs."""
import http.client, pathlib, re, subprocess, sys, tempfile, os
from html.parser import HTMLParser
class Page(HTMLParser):
 def __init__(self): super().__init__(); self.ids=[]; self.lang=None
 def handle_starttag(self,tag,attrs):
  a=dict(attrs)
  if 'id' in a: self.ids.append(a['id'])
  if tag=='html': self.lang=a.get('lang')
with tempfile.TemporaryDirectory() as td:
 p=subprocess.Popen([sys.argv[1],'-port','0','-dir',td+'/files','-no-browser'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=dict(os.environ,XDG_CONFIG_HOME=td,APPDATA=td))
 try:
  lines=[p.stdout.readline() for _ in range(4)];port=int(re.search(r'127\.0\.0\.1:(\d+)',lines[1])[1]); pages=[]
  for path,lang in [('/','ja'),('/?lang=en','en'),('/?lang=ja','ja'),('/?lang=invalid','ja')]:
   c=http.client.HTTPConnection('127.0.0.1',port,timeout=5);c.request('GET',path);r=c.getresponse();assert r.status==200;assert r.getheader('Content-Security-Policy');html=r.read().decode();c.close();page=Page();page.feed(html);assert page.lang==lang;assert len(page.ids)==len(set(page.ids));pages.append(set(page.ids));assert ('Copy to other pane' in html)==(lang=='en')
  assert all(x==pages[0] for x in pages);print('PASS: 4 language routes, fallback, unique matching IDs, security headers')
 finally:p.terminate();p.wait(timeout=5)
