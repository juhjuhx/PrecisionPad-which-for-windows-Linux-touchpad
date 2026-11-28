import os, subprocess, sys, tempfile, json, re
from pathlib import Path
from playwright.sync_api import sync_playwright

exe = Path(sys.argv[1]).resolve()
output = Path(sys.argv[2]).resolve()
output.mkdir(parents=True, exist_ok=True)
with tempfile.TemporaryDirectory() as tmp:
    env = dict(os.environ, XDG_CONFIG_HOME=tmp, XDG_SESSION_TYPE='x11')
    p = subprocess.Popen([str(exe), '--demo', '--no-open'], stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True, env=env)
    try:
        url=p.stdout.readline().strip()
        assert re.fullmatch(r'http://127\.0\.0\.1:\d+/',url),url
        errors=[]
        with sync_playwright() as pw:
            browser=pw.chromium.launch(executable_path='/usr/bin/chromium',args=['--no-sandbox'])
            page=browser.new_page(viewport={'width':1220,'height':970},device_scale_factor=1)
            page.on('pageerror',lambda e: errors.append(str(e)))
            page.goto(url,wait_until='networkidle')
            page.wait_for_function("document.querySelector('#version').textContent.includes('0.1.0')")
            assert page.locator('#platform').inner_text() == 'LINUX · DEMO'
            assert page.locator('#deviceSelect option').count() == 1
            assert page.locator('#apply').is_disabled()
            page.locator('#speed').fill('73'); page.locator('#save').click()
            page.wait_for_function("document.querySelector('#message').textContent.includes('已儲存')")
            page.reload(wait_until='networkidle')
            page.wait_for_function("document.querySelector('#version').textContent.includes('0.1.0')")
            assert page.locator('#speed').input_value() == '73'
            page.locator('#preset').click()
            assert page.locator('#speed').input_value() == '50'
            assert page.locator('#natural').is_checked()
            page.screenshot(path=str(output/'PrecisionPad-preview.png'),full_page=True,animations='disabled')
            page.set_viewport_size({'width':390,'height':844})
            assert page.evaluate('document.documentElement.scrollWidth <= window.innerWidth + 1')
            assert not errors,errors
            page.locator('#quit').click()
            page.wait_for_function("document.querySelector('#message').textContent.includes('離開')")
            browser.close()
        assert p.wait(timeout=10)==0
        print('PASS demo browser launch, device fixture, real profile save/reload, preset, disabled apply, responsive layout, no JS exceptions, graceful exit')
    finally:
        if p.poll() is None:p.terminate();p.wait(timeout=5)
