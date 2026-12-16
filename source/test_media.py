"""Optional browser verification: pip install playwright pillow; Chromium and ffmpeg required."""
import io, os, pathlib, re, subprocess, sys, tempfile, urllib.parse
from PIL import Image
from playwright.sync_api import sync_playwright, expect

with tempfile.TemporaryDirectory() as tmp:
    root=pathlib.Path(tmp)/'files';root.mkdir()
    Image.new('RGB',(800,400),'#d56636').save(root/'写真.png')
    Image.new('RGB',(400,800),'#3265d5').save(root/'portrait.jpg')
    (root/'fake.jpg').write_text('<html><script>alert(1)</script></html>')
    (root/'text.txt').write_text('example')
    (root/'x.svg').write_text('<svg xmlns="http://www.w3.org/2000/svg"/>')
    subprocess.run(['ffmpeg','-loglevel','error','-f','lavfi','-i','color=c=blue:s=320x180:d=2','-c:v','libvpx','-an',str(root/'movie.webm')],check=True)
    p=subprocess.Popen([sys.argv[1],'-port','0','-dir',str(root),'-no-browser'],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,text=True,env=dict(os.environ,XDG_CONFIG_HOME=tmp,APPDATA=tmp))
    try:
        lines=[p.stdout.readline() for _ in range(4)]; base=re.search(r'http://127\.0\.0\.1:\d+',lines[1])[0];code=lines[2].split(': ')[1].strip()
        with sync_playwright() as pw:
            browser=pw.chromium.launch(executable_path=os.environ.get('CHROMIUM','/usr/bin/chromium'),args=['--no-sandbox'])
            page=browser.new_page(viewport={'width':1100,'height':900}); errors=[];page.on('pageerror',lambda e:errors.append(str(e)))
            url=lambda route,path:base+'/api/'+route+'?'+urllib.parse.urlencode({'path':path})
            assert page.request.get(url('thumbnail','写真.png')).status==401
            page.goto(base+'#'+code)
            expect(page.locator('#files.gallery')).to_be_visible()
            page.locator('#files').scroll_into_view_if_needed()
            photo=page.get_by_role('button',name='写真.png をプレビュー')
            expect(photo.locator('img')).to_have_css('opacity','1',timeout=10000)
            expect(page.get_by_role('button',name='movie.webm をプレビュー').locator('img')).to_have_css('opacity','1',timeout=15000)
            assert Image.open(io.BytesIO(page.request.get(url('thumbnail','写真.png')).body())).size==(256,128)
            assert Image.open(io.BytesIO(page.request.get(url('thumbnail','portrait.jpg')).body())).size==(128,256)
            assert page.request.get(url('preview','fake.jpg')).status==415
            assert page.request.get(url('preview','x.svg')).status==415
            assert page.request.get(url('thumbnail','../outside.png')).status==404
            assert page.request.get(url('preview','movie.webm'),headers={'Range':'bytes=0-99'}).status==206
            photo.click();expect(page.locator('#preview')).to_be_visible();expect(page.locator('#previewMedia img')).to_be_visible();page.keyboard.press('Escape');expect(page.locator('#preview')).to_be_hidden()
            page.get_by_role('button',name='movie.webm をプレビュー').click();expect(page.locator('#previewMedia video')).to_be_visible();page.locator('#previewClose').click()
            page.locator('#listView').click();expect(page.locator('#listView')).to_have_attribute('aria-pressed','true');page.reload();expect(page.locator('#listView')).to_have_attribute('aria-pressed','true');page.locator('#gridView').click();expect(page.locator('#files.gallery')).to_be_visible()
            page.locator('#filter').fill('写真');expect(page.locator('#files .file')).to_have_count(1);page.locator('#filter').fill('');expect(page.locator('#files .file')).to_have_count(6)
            page.set_viewport_size({'width':390,'height':844});assert page.locator('body').evaluate('(e)=>e.scrollWidth<=innerWidth')
            assert not errors, errors
            browser.close()
        print('PASS: thumbnail resize, server video thumbnail, preview, fallback security, authentication, range, view persistence, filtering, mobile layout')
    finally:p.terminate();p.wait(timeout=10)
