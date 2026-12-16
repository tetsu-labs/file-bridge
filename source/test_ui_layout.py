"""Browser smoke test for the embedded UI; requires Playwright + Chromium."""
import os, pathlib, re, subprocess, sys, tempfile
from playwright.sync_api import sync_playwright
with tempfile.TemporaryDirectory() as td:
    env=dict(os.environ,XDG_CONFIG_HOME=td,APPDATA=td)
    p=subprocess.Popen([sys.argv[1],'-port','0','-dir',str(pathlib.Path(td)/'received'),'-no-browser'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=env)
    try:
        lines=[p.stdout.readline() for _ in range(4)]
        port=int(re.search(r'127\.0\.0\.1:(\d+)',lines[1])[1]);code=lines[2].split(': ')[1].strip()
        with sync_playwright() as w:
            browser=w.chromium.launch(executable_path=os.environ.get('CHROMIUM','/usr/bin/chromium'),args=['--no-sandbox','--disable-dev-shm-usage','--no-proxy-server'])
            page=browser.new_page(viewport={'width':390,'height':844},is_mobile=True,has_touch=True)
            errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
            page.goto(f'http://127.0.0.1:{port}/',wait_until='domcontentloaded',timeout=10000)
            page.locator('#code').fill(code);page.locator('#loginForm button').click();page.locator('#app').wait_for(state='visible',timeout=10000)
            assert page.locator('#sendPanel').is_visible();assert page.locator('#filesPanel').is_visible();assert not page.locator('#diagPC').is_visible()
            page.locator('summary').filter(has_text='共有フォルダー・ごみ箱・高度な設定').click();assert page.locator('#diagPC').is_visible()
            page.locator('summary').filter(has_text='共有フォルダー・ごみ箱・高度な設定').click()
            page.locator('#pick').set_input_files({'name':'ui-test.txt','mimeType':'text/plain','buffer':b'UI smoke test'})
            page.locator('#files').get_by_text('ui-test.txt',exact=True).wait_for(timeout=20000)
            assert (pathlib.Path(td)/'received'/'ui-test.txt').read_bytes()==b'UI smoke test'
            assert not errors,errors
            assert page.evaluate('document.documentElement.scrollWidth <= innerWidth + 1')
            browser.close()
        print('PASS: mobile viewport, login, collapsed tools, upload, file listing, no JS errors or horizontal overflow')
    finally:
        p.terminate();p.wait(timeout=5)
