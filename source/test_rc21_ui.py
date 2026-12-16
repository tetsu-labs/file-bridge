import os,pathlib,re,subprocess,tempfile,sys
from playwright.sync_api import sync_playwright
with tempfile.TemporaryDirectory() as td:
 root=pathlib.Path(td)/'received';root.mkdir();(root/'sample.txt').write_text('test')
 p=subprocess.Popen([sys.argv[1],'-port','0','-dir',str(root),'-no-browser'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=dict(os.environ,XDG_CONFIG_HOME=td,APPDATA=td))
 try:
  url=code=None
  for line in p.stdout:
   if line.startswith('Windows: '):url=line.strip().split(' ',1)[1]
   if line.startswith('Windows-only recovery code'):code=line.strip().split(': ',1)[1];break
  assert url and code
  with sync_playwright() as w:
   browser=w.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox','--disable-dev-shm-usage','--no-proxy-server'])
   for lang in ['ja','en']:
    page=browser.new_page(viewport={'width':390,'height':844},is_mobile=True,has_touch=True); errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
    page.goto(url+'/?lang='+lang,wait_until='domcontentloaded');page.locator('#code').fill(code);page.locator('#loginForm button').click();page.locator('#mobilePaneTabs button').nth(1).wait_for(timeout=10000);page.locator('#mobilePaneTabs button').nth(1).click()
    row=page.locator('.dualPane.active .dualRow').filter(has_text='sample.txt');row.wait_for(timeout=10000);row.locator('input').check();assert page.locator('#dualClear').is_enabled();assert page.locator('#dualDestination').inner_text();page.locator('#dualClear').click();assert page.locator('#dualClear').is_disabled();assert not row.locator('input').is_checked();assert page.evaluate('document.documentElement.scrollWidth <= innerWidth+1');assert not errors,errors;page.close();print('PASS mobile Chromium',lang)
   browser.close()
 finally:p.terminate();p.wait(timeout=5)
