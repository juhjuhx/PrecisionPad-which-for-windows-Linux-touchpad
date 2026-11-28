'use strict';
const $ = id => document.getElementById(id);
const token = document.querySelector('meta[name="precisionpad-token"]').content;
const keys = ['speed','natural','tap','twoFinger','pinch','typingGuard','tapDrag','scrollFactor','adaptive','drag','gain','threshold','grace'];
const numbers = ['speed','scrollFactor','gain','threshold','grace'];
const preset = {speed:50,natural:true,tap:true,twoFinger:true,pinch:true,typingGuard:true,tapDrag:false,scrollFactor:1,adaptive:true,drag:false,gain:1.8,threshold:4,grace:160};
let ds = [], demo = false, busy = false, pending = false, exiting = false, saved = null, profileOrigin = "UNKNOWN";
function profile() {
    const p = {};
    for (const k of keys) p[k] = numbers.includes(k) ? Number($(k).value) : $(k).checked;
    return p;
}
function updateVals() {
    for (const k of numbers) $(k+'Val').textContent = $(k).value;
    $('savedState').textContent = saved ? (profileOrigin === 'SAVED' ? '已儲存' : profileOrigin === 'DEFAULTS' ? '預設基準' : '來源未確認') : '未取得';
    $('draftState').textContent = !saved ? '尚未比對' : keys.every(k => profile()[k] === saved[k]) ? '與儲存值一致' : '尚未儲存';
}
function invalidatePreview() {
    $('previewTable').hidden = true;
    $('previewRows').replaceChildren();
    $('previewState').textContent = demo ? 'DEMO：沒有實際系統值可供讀取。' : '尚未預覽此草稿與裝置。請重新預覽。';
    $('previewNotes').textContent = '';
}
function paint(p) {
    for (const k of keys) { if (numbers.includes(k)) $(k).value=p[k]; else $(k).checked=p[k]; }
    updateVals(); invalidatePreview();
}
function showPreview(j) {
    const rows = $('previewRows'); rows.replaceChildren();
    for (const c of j.changes || []) {
        const row = document.createElement('tr');
        for (const v of [c.key, c.before.missing ? '未設定（系統預設）' : c.before.data, c.after.missing ? '移除設定值' : c.after.data]) {
            const td = document.createElement('td'); td.textContent = String(v); row.append(td);
        }
        rows.append(row);
    }
    $('previewTable').hidden = rows.children.length === 0;
    $('previewState').textContent = rows.children.length ? `唯讀預覽：${rows.children.length} 項預計修改。尚未寫入；實際生效未驗證。` : '沒有可列出的差異；不代表所有功能皆受支援或已生效。';
    $('previewNotes').textContent = (j.notes || []).join('\n');
}
for (const k of keys) $(k).addEventListener('input', () => {updateVals(); invalidatePreview();});
$('deviceSelect').addEventListener('change', invalidatePreview);
function msg(text, err=false) { $('message').textContent=text; $('message').classList.toggle('error',err); }
function controls() {
    const unavailable=ds.length===0 || demo;
    for (const k of ['refresh','preset','save','preview','apply','rollback','commit','start','stop','settings','quit',...keys,'deviceSelect']) $(k).disabled=busy||exiting;
    $('preview').disabled ||= unavailable;
    $('apply').disabled ||= unavailable||pending;
    $('rollback').disabled ||= demo||!pending;
    $('commit').disabled ||= demo||!pending;
    $('start').disabled ||= unavailable;
    $('stop').disabled ||= demo;
    $('settings').disabled ||= demo;
    $('pending').textContent=pending?'有待確認的備份。請復原或確認保留，才能再次套用。':'沒有待確認的變更。';
}
async function api(action,{quiet=false}={}) {
    if (busy||exiting) return;
    busy=true; controls(); invalidatePreview();
    try {
        const i=Number($('deviceSelect').value);
        const body={action,profile:profile()};
        if(ds.length&&Number.isInteger(i)&&ds[i]) body.device=ds[i];
        const res=await fetch('/api',{method:'POST',headers:{'Content-Type':'application/json','X-PrecisionPad':token},body:JSON.stringify(body)});
        const j=await res.json();
        if(typeof j.pending==='boolean') pending=j.pending;
        if(j.dragStatus) $('dragStatus').textContent=j.dragStatus;
        if(!res.ok||j.error) throw Error(j.error||'HTTP '+res.status);
        if(action==='status') {
            const old=ds[i]?.id;
            ds=j.devices||[]; demo=j.demo; saved=j.profile; profileOrigin=j.profileOrigin;
            document.body.dataset.os=j.platform;
            $('platform').textContent=j.platform.toUpperCase()+(demo?' · DEMO':'');
            $('version').textContent=j.version;
            $('deviceSelect').replaceChildren();
            for(let n=0;n<ds.length;n++) {const o=document.createElement('option'); o.value=String(n); o.textContent=ds[n].name; $('deviceSelect').append(o); if(ds[n].id===old) o.selected=true;}
            if(!ds.length){const o=document.createElement('option');o.textContent='沒有可用裝置';o.value='-1';$('deviceSelect').append(o);}
            $('diagnostic').textContent=j.diagnostic||(ds.length?'裝置已偵測；原生手勢及報告模式仍需實測。':'未偵測到可用觸控板。');
            if(!quiet) paint(saved); else {updateVals(); invalidatePreview();}
            if(!quiet)msg(demo?'預覽模式：不會修改任何系統設定。':j.diagnostic||'設定介面已就緒。');
        } else if(action==='preview') { showPreview(j); msg('預覽完成；沒有寫入系統設定。'); }
        else if(action==='save') {saved=body.profile;profileOrigin="SAVED";updateVals();msg('偏好已儲存，尚未套用。');}
        else if(action==='quit') {exiting=true;msg('PrecisionPad 已收到離開指令。可以關閉此頁。');}
        else if(j.notes?.length) {msg(j.notes.join('\n'));}
        else msg({apply:'設定寫入並讀回確認；手勢生效仍需實測。',rollback:'已復原備份的設定。',commit:'已確認保留設定，備份已清除。',start:'實驗性三指拖曳引擎已啟動。',stop:'停止程序完成；合成釋放送出成功或無需釋放。',settings:'已送出開啟系統設定的指令。'}[action]||'操作完成。');
    } catch(e) {msg(String(e.message||e),true);}
    finally {busy=false;controls();}
}
$('preset').onclick=()=>{paint(preset);msg('macOS 偏好已載入，尚未套用。');};
$('refresh').onclick=()=>api('status',{quiet:true});
for(const k of ['save','preview','apply','rollback','commit','start','stop','settings','quit']) $(k).onclick=()=>{
    if(k==='commit'&&!confirm('確認保留目前設定並清除復原備份？'))return;
    if(k==='start'&&!confirm('這是尚未實機驗證的輸入引擎。請先關閉原生三指滑動／輕觸與雙擊拖曳，並在安全的測試視窗中試用。'))return;
    api(k);
};
paint(preset);api('status');
