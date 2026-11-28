"""R04 actual HTML/JS in Chromium with mocked API (not live backend/hardware E2E)."""
from pathlib import Path
from playwright.sync_api import sync_playwright
import sys
root=Path(__file__).resolve().parents[1]; out=Path(sys.argv[1]);out.mkdir(parents=True,exist_ok=True)
html=(root/'ui/index.html').read_text().replace('__TOKEN__','fixture-token').replace('<link rel="stylesheet" href="/style.css">','').replace('<script src="/app.js"></script>','')
with sync_playwright() as pw:
    b=pw.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox'])
    page=b.new_page(viewport={'width':1180,'height':920},device_scale_factor=1,color_scheme='light');errors=[]
    page.on('pageerror',lambda e:errors.append(str(e)))
    page.set_content(html);page.add_style_tag(content=(root/'ui/style.css').read_text())
    page.evaluate('''() => {window.calls=[];window.mockProfile={speed:50,natural:true,tap:true,twoFinger:true,pinch:true,typingGuard:true,tapDrag:false,scrollFactor:1,adaptive:true,drag:false,gain:1.8,threshold:4,grace:160};window.fetch=async (_,opts)=>{let q=JSON.parse(opts.body);calls.push(q.action);let data={pending:false,dragStatus:'FIXTURE: no capture'};if(q.action==='status')Object.assign(data,{devices:[{id:'fixture',name:'模擬 Precision Touchpad',fingerprint:'fixture',gesture:true}],profile:mockProfile,profileOrigin:'DEFAULTS',platform:'windows',version:'0.1.0-preview-r04',demo:false});if(q.action==='preview')Object.assign(data,{changes:[{key:'AAPThreshold',before:{data:'4'},after:{data:'0'}},{key:'CursorSpeed',before:{data:'10'},after:{data:'14'}}],effective:'NOT_VERIFIED',notes:['模擬回執：尚未實機驗收']});if(q.action==='save')mockProfile=q.profile;return {ok:true,json:async()=>data}};}''')
    page.add_script_tag(content=(root/'ui/app.js').read_text());page.wait_for_function("document.querySelector('#version').textContent.includes('r04')")
    assert page.locator('#savedState').inner_text()=='預設基準'
    page.locator('#speed').fill('70');assert page.locator('#draftState').inner_text()=='尚未儲存'
    page.locator('#typingGuard').uncheck();page.locator('#preview').click();page.wait_for_function("document.querySelector('#previewRows').children.length===2")
    assert page.locator('#previewState').inner_text().startswith('唯讀預覽') and page.locator('#previewTable').is_visible()
    page.locator('#preview-title').scroll_into_view_if_needed();page.screenshot(path=str(out/'windows-preview-fixture.png'),animations='disabled')
    page.locator('#speed').fill('75');assert page.locator('#previewTable').is_hidden()
    page.locator('#save').click();page.wait_for_function("document.querySelector('#savedState').textContent==='已儲存'")
    assert page.locator('#draftState').inner_text()=='與儲存值一致';assert page.evaluate('calls')==['status','preview','save']
    page.set_viewport_size({'width':390,'height':844});assert page.evaluate('document.documentElement.scrollWidth<=window.innerWidth+1')
    assert not errors,errors;b.close()
    print('PASS browser fixture: actual HTML/CSS/JS, draft/preview/invalidate/save, no apply call, mobile width, no JS errors; mocked API')
