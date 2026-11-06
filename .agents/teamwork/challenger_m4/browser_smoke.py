#!/usr/bin/env python3
"""Check Phase 4 in real Chromium with test-owned Wails data."""

import copy
import importlib.util
import json
import os
import traceback
from pathlib import Path

from playwright.sync_api import sync_playwright


OUTPUT = Path(__file__).parent
spec = importlib.util.spec_from_file_location("phase3", OUTPUT.parent / "challenger_m3/browser_smoke.py")
phase3 = importlib.util.module_from_spec(spec)
spec.loader.exec_module(phase3)
URL = os.environ.get("DESKMATION_TEST_URL", "http://127.0.0.1:5194")
SHOTS = Path("/tmp/deskmation-phase4-browser")
phase3.SHOTS = SHOTS
WORKFLOWS = copy.deepcopy(phase3.WORKFLOWS) + [
    phase3.workflow(f"dense-{i}", f"Dense Workflow {i:02d}", [phase3.node(f"dense-node-{i}", 100, 100)])
    for i in range(70)
]
phase3.WORKFLOWS = WORKFLOWS
DESCRIPTORS = copy.deepcopy(phase3.DESCRIPTORS) + [
    {"type": f"deskmation.dense{i}", "name": f"Dense Action {i:02d}", "category": "action",
     "description": f"Dense catalog fixture {i}", "icon": "Globe", "outputs": ["main"]}
    for i in range(80)
]
DESCRIPTORS[1]["properties"] += [
    {"name": f"field{i}", "displayName": f"Tall parameter {i}", "type": "string", "placeholder": f"Field {i}"}
    for i in range(26)
]
DESCRIPTORS[1]["properties"] += [{"name": "longText", "displayName": "Long text", "type": "textarea", "placeholder": "Long text"}]
CREDENTIALS = [{"id": f"cred-{i}", "name": f"Test Credential {i:02d}", "type": "testAuth", "data": {"token": "fixture-only"}}
               for i in range(24)]
CREDENTIAL_TYPES = [{"type": "testAuth", "displayName": "Test Authentication", "description": "Test-owned fixture",
                     "properties": [{"name": "token", "displayName": "Token", "type": "string", "placeholder": "Test token"}] +
                     [{"name": f"field{i}", "displayName": f"Credential field {i}", "type": "string", "placeholder": f"Credential field {i}"}
                      for i in range(22)]}]
RESULT = {"executionId": "test-execution", "workflowId": "editable", "status": "success",
          "startedAt": "2026-11-06T00:00:00Z", "finishedAt": "2026-11-06T00:00:01Z", "nodeResults": {}}
for i in range(8):
    node_id = "b" if i == 0 else f"result-{i}"
    RESULT["nodeResults"][node_id] = {
        "nodeId": node_id, "nodeName": f"Result Node {i}", "status": "success", "executionTime": 1000000,
        "data": [[{"json": {"index": j, "text": "x" * 450}} for j in range(90)]],
        "logs": [f"Fixture log {j}: " + "y" * 30 for j in range(80)]}
EXECUTIONS = [{"executionId": "test-execution", "workflowId": "editable", "workflowName": "Editable Workflow",
               "status": "success", "startedAt": RESULT["startedAt"], "finishedAt": RESULT["finishedAt"], "durationMs": 1000}]
EXECUTIONS += [{**EXECUTIONS[0], "executionId": f"dense-ex-{i}", "workflowName": f"Dense Execution {i:02d}"} for i in range(30)]
MOCK = phase3.MOCK + """
window.testWorkflows = %s;
window.testCredentials = %s;
window.testExecutions = %s;
window.testResult = %s;
Object.assign(window.testBackend, {credentialSaveCalls: [], credentialDeleteCalls: [], workflowDeleteCalls: [],
    credentialDelay: false, credentialLoadDelay: false, credentialFail: false, inspectCalls: 0});
Object.assign(window.go.main.App, {
    GetAvailableNodes: async () => %s,
    GetCredentialTypes: async () => %s,
    ListCredentials: async () => structuredClone(window.testCredentials),
    GetCredential: async id => {
        if (window.testBackend.credentialLoadDelay) await new Promise(resolve => window.testBackend.resolveCredentialLoad=resolve);
        return structuredClone(window.testCredentials.find(c=>c.id===id));
    },
    SaveCredential: async credential => {
        window.testBackend.credentialSaveCalls.push(structuredClone(credential));
        if (window.testBackend.credentialDelay) await new Promise(resolve=>window.testBackend.resolveCredentialSave=resolve);
        if (window.testBackend.credentialFail) throw new Error('Test credential save error');
        const i=window.testCredentials.findIndex(c=>c.id===credential.id);
        if(i<0) window.testCredentials.push(structuredClone(credential)); else window.testCredentials[i]=structuredClone(credential);
    },
    DeleteCredential: async id => {window.testBackend.credentialDeleteCalls.push(id);window.testCredentials=window.testCredentials.filter(c=>c.id!==id);},
    DeleteWorkflow: async id => {window.testBackend.workflowDeleteCalls.push(id);window.testWorkflows=window.testWorkflows.filter(w=>w.id!==id);},
    ListExecutions: async () => structuredClone(window.testExecutions),
    GetExecution: async () => {window.testBackend.inspectCalls++;return structuredClone(window.testResult);},
    ClearExecutions: async () => {window.testExecutions=[];},
});
""" % tuple(json.dumps(value) for value in (WORKFLOWS, CREDENTIALS, EXECUTIONS, RESULT, DESCRIPTORS, CREDENTIAL_TYPES))


def buttons(page, label, checks, root=None):
    rows = (root or page.locator("body")).locator("button").evaluate_all("""els => els.filter(el=>el.getClientRects().length && !el.closest('.react-flow__controls')).map(el=>{
      const s=getComputedStyle(el);return {text:el.innerText.trim(),label:el.getAttribute('aria-label'),classes:el.className,
      height:el.getBoundingClientRect().height,padding:s.padding,paddingLeft:s.paddingLeft,width:el.getBoundingClientRect().width,type:el.type,
      disabled:el.disabled,opacity:s.opacity,background:s.backgroundColor,color:s.color};})""")
    assert rows, label
    for row in rows:
        assert "focus-visible:outline-2" in row["classes"], (label, "Not shared Button", row)
        expected = 36 if "h-9" in row["classes"].split() else 32
        assert abs(row["height"] - expected) < 0.2, (label, "Shared height overridden", row)
        expected_padding = "0px" if "p-0" in row["classes"].split() else "16px" if expected == 36 else "12px"
        assert row["paddingLeft"] == expected_padding, (label, "Shared padding overridden", row)
        if row["text"] in ("", "✕", "×"):
            assert row["label"], (label, "Missing icon label", row)
        if row["disabled"]:
            assert row["opacity"] == "0.5", (label, "Disabled opacity overridden", row)
        assert row["type"] == "button", (label, "Unexpected form submission", row)
    first = (root or page.locator("body")).locator("button:not(:disabled)").first
    page.keyboard.press("ArrowLeft")
    first.focus()
    page.wait_for_timeout(200)
    focus = first.evaluate("""el=>{const swatch=document.createElement('span');swatch.style.color='var(--color-indigo-400)';document.body.append(swatch);
      const expected=getComputedStyle(swatch).color;swatch.remove();const s=getComputedStyle(el);return {color:s.outlineColor,expected,width:s.outlineWidth,visible:el.matches(':focus-visible')};}""")
    assert focus["visible"] and focus["width"] == "2px" and focus["color"] == focus["expected"], (label, focus)
    checks.append({"buttons": label, "count": len(rows), "heights": sorted(set(row["height"] for row in rows))})
    return rows


def semantic(locator, variant):
    assert f"bg-{variant}" in locator.get_attribute("class"), locator.get_attribute("class")


def geometry(page):
    return page.evaluate("""()=>({canvas:[...document.querySelectorAll('.react-flow, .react-flow__controls, .react-flow__minimap')].map(el=>{
      const r=el.getBoundingClientRect();return {class:el.className,x:r.x,y:r.y,w:r.width,h:r.height,right:r.right};}),
      dock:[...document.querySelectorAll('aside[aria-label^="Right Dock"]')].map(el=>{const r=el.getBoundingClientRect();return {x:r.x,w:r.width,h:r.height};}),
      viewport:document.querySelector('.react-flow__viewport')?.style.transform})""")


def scroll_region(page, name, checks, locator=None, horizontal=False):
    region = locator or page.get_by_role("region", name=name, exact=True)
    region.scroll_into_view_if_needed()
    region.evaluate("el=>{el.scrollTop=0;el.scrollLeft=0;}")
    before_geometry = geometry(page)
    info = region.evaluate("""el=>{const s=getComputedStyle(el); const bar=getComputedStyle(el,'::-webkit-scrollbar');
      return {height:el.clientHeight,total:el.scrollHeight,width:el.clientWidth,totalWidth:el.scrollWidth,
      overflowY:s.overflowY,overflowX:s.overflowX,scrollbarWidth:s.scrollbarWidth,scrollbarColor:s.scrollbarColor,
      barWidth:bar.width,tabIndex:el.tabIndex,classes:el.className};}""")
    assert "custom-scrollbar" in info["classes"], (name, info)
    assert info["tabIndex"] == 0, (name, "Cannot focus scroll region", info)
    assert info["height"] > 30 and info["total"] > info["height"] + 20, (name, "Fixture does not overflow", info)
    assert info["overflowY"] in ("auto", "scroll"), (name, info)
    assert info["scrollbarWidth"] == "thin", (name, "Scoped style missing", info)
    region.hover(position={"x": 4, "y": 4})
    page.mouse.wheel(0, 400)
    page.wait_for_timeout(250)
    wheel = region.evaluate("el=>el.scrollTop")
    assert wheel > 0, (name, "Mouse wheel did not scroll", info)
    region.evaluate("el=>el.scrollTop=0")
    region.focus()
    page.keyboard.press("PageDown")
    page.wait_for_timeout(250)
    keyboard = region.evaluate("el=>el.scrollTop")
    assert keyboard > 0, (name, "PageDown did not scroll", info)
    region.evaluate("el=>el.scrollTop=0")
    region.focus()
    for _ in range(18 if name == "Node catalog list" else 1):
        page.keyboard.press("ArrowDown")
    page.wait_for_timeout(150)
    arrow = region.evaluate("el=>el.scrollTop")
    assert arrow > 0, (name, "ArrowDown did not scroll", info)
    if horizontal:
        assert info["totalWidth"] > info["width"], (name, info)
        region.evaluate("el=>el.scrollLeft=0")
        region.focus()
        page.keyboard.press("ArrowRight")
        page.wait_for_timeout(150)
        assert region.evaluate("el=>el.scrollLeft") > 0, (name, "ArrowRight did not scroll")
    after_geometry = geometry(page)
    assert after_geometry == before_geometry, (name, "Scrolling changed canvas/dock", before_geometry, after_geometry)
    if name in ("Workflow list", "Node catalog list", "Execution list"):
        last = page.get_by_text({"Workflow list": "Dense Workflow 69", "Node catalog list": "Dense Action 79", "Execution list": "Dense Execution 29"}[name], exact=True)
        region.evaluate("el=>el.scrollTop=el.scrollHeight")
        reach = last.evaluate("""el=>{const parent=el.closest('[role=region]');const r=el.getBoundingClientRect();const p=parent.getBoundingClientRect();
          return {top:r.top,bottom:r.bottom,parentTop:p.top,parentBottom:p.bottom};}""")
        assert reach["top"] >= reach["parentTop"] and reach["bottom"] <= reach["parentBottom"], (name, "Final row is clipped", reach)
        checks.append({"last_row_reachable": name, "geometry": reach})
        region.evaluate("el=>el.scrollTop=0")
    checks.append({"scroll": name, "height": info["height"], "total": info["total"], "width": info["width"],
                   "wheel": wheel, "PageDown": keyboard, "ArrowDown": arrow, "scrollbarColor": info["scrollbarColor"]})


def button_contract(page, checks):
    page.evaluate("""async()=>{
      const {Button}=await import('/src/components/ui/Button.tsx');
      const {default:React}=await import('/node_modules/.vite/deps/react.js');
      const {default:ReactDOM}=await import('/node_modules/.vite/deps/react-dom_client.js');
      const host=document.createElement('div');host.id='button-contract';host.style='position:fixed;inset:0;background:#020617;z-index:9999;padding:20px';document.body.append(host);
      window.buttonCalls={click:0,submit:0,ref:null};
      const elements=[];
      for(const variant of ['primary','secondary','danger','ghost'])for(const size of ['sm','md','icon'])
        elements.push(React.createElement(Button,{key:variant+size,variant,size,'data-testid':variant+'-'+size,'aria-label':size==='icon'?variant+' icon':undefined},size==='icon'?null:variant+' '+size));
      elements.push(React.createElement(Button,{key:'disabled',disabled:true,'data-testid':'disabled',onClick:()=>window.buttonCalls.click++},'Disabled'));
      elements.push(React.createElement(Button,{key:'icon-loading',size:'icon',loading:true,'data-testid':'icon-loading','aria-label':'Busy icon'},React.createElement('svg',{width:14,height:14,'aria-hidden':true})));
      elements.push(React.createElement('form',{key:'form',onSubmit:e=>{e.preventDefault();window.buttonCalls.submit++;}},
        React.createElement(Button,{type:'submit',loading:true,'data-testid':'loading',onClick:()=>window.buttonCalls.click++},'Pending'),
        React.createElement(Button,{type:'submit','data-testid':'submit',name:'nativeName',value:'nativeValue',title:'Native title',ref:el=>window.buttonCalls.ref=el},'Submit'),
        React.createElement(Button,{'data-testid':'default',onClick:()=>window.buttonCalls.click++},'Default')));
      window.buttonRoot=ReactDOM.createRoot(host);window.buttonRoot.render(React.createElement('div',null,elements));
    }""")
    page.get_by_test_id("submit").wait_for()
    snapshots = {}
    for variant in ("primary", "secondary", "danger", "ghost"):
        for size in ("sm", "md", "icon"):
            locator = page.get_by_test_id(f"{variant}-{size}")
            info = locator.evaluate("""el=>{const s=getComputedStyle(el);return {height:el.offsetHeight,width:el.offsetWidth,
              paddingLeft:s.paddingLeft,paddingRight:s.paddingRight,paddingTop:s.paddingTop,background:s.backgroundColor,color:s.color,border:s.borderColor};}""")
            assert info["height"] == (36 if size == "md" else 32), info
            assert info["paddingLeft"] == {"sm": "12px", "md": "16px", "icon": "0px"}[size], info
            assert info["paddingRight"] == info["paddingLeft"], info
            if size == "icon":
                assert info["width"] == 32, info
            snapshots[f"{variant}-{size}"] = info
    assert len(set(snapshots[f"{v}-sm"]["background"] for v in ("primary", "secondary", "danger", "ghost"))) == 4
    page.keyboard.press("Tab")
    page.get_by_test_id("primary-sm").focus()
    page.wait_for_timeout(250)
    focus = page.get_by_test_id("primary-sm").evaluate("el=>{const s=getComputedStyle(el);return {visible:el.matches(':focus-visible'),width:s.outlineWidth,offset:s.outlineOffset,color:s.outlineColor};}")
    assert focus["visible"] and focus["width"] == "2px" and focus["offset"] == "2px", focus
    for variant in ("primary", "secondary", "danger", "ghost"):
        control = page.get_by_test_id(f"{variant}-sm")
        control.focus()
        page.wait_for_timeout(200)
        color = control.evaluate("""el=>{const swatch=document.createElement('span');swatch.style.color='var(--color-indigo-400)';document.body.append(swatch);
          const expected=getComputedStyle(swatch).color;swatch.remove();return {actual:getComputedStyle(el).outlineColor,expected};}""")
        assert color["actual"] == color["expected"], (variant, color)
    for identifier in ("disabled", "loading"):
        control = page.get_by_test_id(identifier)
        assert control.is_disabled()
        assert control.evaluate("el=>getComputedStyle(el).opacity") == "0.5"
        control.evaluate("el=>el.click()")
    assert page.get_by_test_id("loading").get_attribute("aria-busy") == "true"
    icon_bounds = page.get_by_test_id("icon-loading").evaluate("""el=>{const r=el.getBoundingClientRect();return {width:r.width,height:r.height,children:[...el.querySelectorAll('svg')].map(icon=>{
      const b=icon.getBoundingClientRect();return {left:b.left,right:b.right,top:b.top,bottom:b.bottom,visible:!!icon.getClientRects().length};}),left:r.left,right:r.right,top:r.top,bottom:r.bottom};}""")
    assert icon_bounds["width"] == 32 and icon_bounds["height"] == 32, icon_bounds
    assert all(not b["visible"] or (b["left"] >= icon_bounds["left"] and b["right"] <= icon_bounds["right"] and b["top"] >= icon_bounds["top"] and b["bottom"] <= icon_bounds["bottom"]) for b in icon_bounds["children"]), icon_bounds
    assert page.evaluate("window.buttonCalls.click===0 && window.buttonCalls.submit===0")
    assert page.evaluate("window.buttonCalls.ref===document.querySelector('[data-testid=submit]') && window.buttonCalls.ref instanceof HTMLButtonElement")
    assert page.get_by_test_id("submit").get_attribute("title") == "Native title"
    assert page.get_by_test_id("submit").get_attribute("name") == "nativeName"
    assert page.get_by_test_id("submit").get_attribute("value") == "nativeValue"
    page.get_by_test_id("default").click()
    assert page.evaluate("window.buttonCalls.click===1 && window.buttonCalls.submit===0")
    page.get_by_test_id("submit").click()
    assert page.evaluate("window.buttonCalls.submit===1")
    checks.append({"button_contract": snapshots, "focus": focus, "native_props_ref_type": "PASS", "disabled_loading_no_click_or_submit": "PASS"})
    page.evaluate("window.buttonRoot.unmount();document.querySelector('#button-contract').remove()")


def header_layout_menu(page, checks):
    phase3.header_menu_dashboard(page, checks)
    buttons(page, "Header", checks, page.locator("header"))
    phase3.menu(page)
    buttons(page, "Workflow menu", checks, page.get_by_role("menu"))
    page.keyboard.press("Escape")
    trigger = page.get_by_role("button", name="Workflow menu", exact=True)
    trigger.focus()
    page.keyboard.press("ArrowUp")
    assert page.get_by_role("menuitem").last.evaluate("el=>el===document.activeElement")
    page.keyboard.press("Tab")
    page.wait_for_timeout(100)
    assert not page.get_by_role("menu").count()
    assert page.evaluate("!document.activeElement.closest('[role=menu]') && document.activeElement!==document.body"), "Tab must retain native focus after menu closes"
    for width in (800, 1024, 1440):
        page.set_viewport_size({"width": width, "height": 900})
        for mode in ("catalog", "details", "collapsed"):
            if mode == "details":
                page.locator('.react-flow__node[data-id="b"]').click()
            elif mode == "collapsed":
                page.get_by_role("button", name="Close node details", exact=True).click()
                page.get_by_role("button", name="Close catalog", exact=True).click()
            else:
                expand = page.get_by_role("button", name="Expand Right Dock", exact=True)
                if expand.count(): expand.click()
            page.wait_for_timeout(350)
            g = geometry(page)
            dock = g["dock"][0]
            assert abs(dock["x"]+dock["w"]-width)<1, (width, mode, g)
            for element in g["canvas"]:
                assert element["right"] <= dock["x"]+0.1, (width, mode, "Canvas control overlaps dock", g)
            buttons(page, f"Dock {mode} {width}", checks, page.locator('aside[aria-label^="Right Dock"]'))
            page.screenshot(path=str(SHOTS / f"layout-{width}-{mode}.png"))
    checks.append("Header menu refs retain Escape, native Tab, outside click, selection, and arrow/Home/End behavior. Controls and minimap stay outside all dock modes at 800/1024/1440.")


def dashboard_actions(page, checks):
    buttons(page, "Dashboard navigation and workflow actions", checks)
    semantic(page.get_by_role("button", name="Add workflow", exact=True), "indigo-600")
    semantic(page.get_by_role("button", name="Delete workflow Editable Workflow", exact=True), "rose-600")
    with page.expect_download() as event:
        page.get_by_role("button", name="Export workflow Editable Workflow", exact=True).click()
    assert json.loads(Path(event.value.path()).read_text())["nodes"] == phase3.EDITABLE["nodes"]
    page.get_by_role("button", name="Duplicate workflow Editable Workflow", exact=True).click()
    page.get_by_text("Editable Workflow (Copy)", exact=True).wait_for()
    assert page.evaluate("window.testBackend.saveCalls.length") == 1
    switch = page.get_by_role("switch", name="Activate workflow Editable Workflow", exact=True)
    switch.click()
    page.wait_for_function("window.testWorkflows.find(w=>w.id==='editable').active")
    assert switch.get_attribute("aria-checked") == "true"
    page.get_by_role("button", name="Delete workflow Editable Workflow (Copy)", exact=True).click()
    page.get_by_text("Editable Workflow (Copy)", exact=True).wait_for(state="detached")
    assert page.evaluate("window.testBackend.workflowDeleteCalls.length") == 1
    page.get_by_role("button", name="Add workflow", exact=True).click()
    page.locator(".react-flow").wait_for()
    assert page.locator('header input[type="text"]').input_value() == "Untitled Workflow"
    assert page.locator('.react-flow__node[data-id="node_1"]').count() == 1
    phase3.back(page)
    for name, heading in (("Executions", "Executions"), ("Credentials", "Credentials"), ("Settings", "Settings & System")):
        page.locator("nav").get_by_role("button", name=name, exact=True).click()
        page.get_by_role("heading", name=heading, exact=True).wait_for()
        buttons(page, f"Dashboard {name}", checks)
    checks.append("Dashboard nav, workflow export/duplicate/activation/delete/create call the test backend and retain shared semantic controls.")


def credentials_actions(page, checks):
    page.locator("nav").get_by_role("button", name="Credentials", exact=True).click()
    page.get_by_role("button", name="New Credential", exact=True).click()
    body = page.get_by_role("region", name="Credential details", exact=True)
    body.wait_for()
    buttons(page, "Credential modal list", checks, body.locator(".."))
    body.get_by_role("button", name="Tạo Mới", exact=True).click()
    body.get_by_placeholder("Ví dụ: GitHub Personal Token, Telegram Bot Token...").fill("New Test Credential")
    body.get_by_placeholder("Test token").fill("only-test-value")
    body.get_by_role("button", name="Hủy", exact=True).click()
    assert page.evaluate("window.testBackend.credentialSaveCalls.length") == 0
    body.get_by_role("button", name="Tạo Mới", exact=True).click()
    body.get_by_placeholder("Ví dụ: GitHub Personal Token, Telegram Bot Token...").fill("New Test Credential")
    body.get_by_placeholder("Test token").fill("only-test-value")
    save = body.get_by_role("button", name="Lưu Bảo Mật", exact=False)
    semantic(save, "indigo-600")
    semantic(body.get_by_role("button", name="Hủy", exact=True), "slate-900")
    page.evaluate("window.testBackend.credentialDelay=true")
    save.click()
    page.wait_for_function("window.testBackend.credentialSaveCalls.length===1")
    assert save.is_disabled(), "Credential Save remains enabled while persistence is pending"
    assert save.get_attribute("aria-busy") == "true", "Credential Save does not expose pending state"
    assert all(control.is_disabled() for control in body.locator("input, select").all()), "Pending Save permits changes to the credential payload"
    for control in (body.get_by_role("button", name="Hủy", exact=True),
                    body.get_by_role("button", name="Quay lại danh sách", exact=True),
                    page.get_by_role("button", name="Close credentials", exact=True)):
        assert control.is_disabled(), "Pending Save permits dismissal or replacement of the editor"
        control.evaluate("el=>el.click()")
    assert body.get_by_placeholder("Test token").input_value() == "only-test-value"
    save.evaluate("el=>el.click()")
    assert page.evaluate("window.testBackend.credentialSaveCalls.length") == 1
    assert not body.get_by_text("Đã lưu thành công!", exact=True).count()
    page.evaluate("window.testBackend.credentialDelay=false;window.testBackend.resolveCredentialSave()")
    body.get_by_text("New Test Credential", exact=True).wait_for()
    assert page.evaluate("window.testCredentials.find(c=>c.name==='New Test Credential').data.token") == "only-test-value"
    page.evaluate("window.testBackend.credentialLoadDelay=true")
    edit = body.get_by_role("button", name="Edit credential New Test Credential", exact=True)
    edit.click()
    page.wait_for_timeout(100)
    assert edit.is_disabled() and edit.get_attribute("aria-busy") == "true"
    page.evaluate("window.testBackend.credentialLoadDelay=false;window.testBackend.resolveCredentialLoad()")
    name = body.get_by_placeholder("Ví dụ: GitHub Personal Token, Telegram Bot Token...")
    name.wait_for()
    assert body.get_by_placeholder("Test token").input_value() == "only-test-value"
    name.fill("Edited Test Credential")
    page.evaluate("window.testBackend.credentialFail=true")
    body.get_by_role("button", name="Lưu Bảo Mật", exact=False).click()
    body.get_by_text("Lỗi khi lưu credential", exact=True).wait_for()
    failed_save = body.get_by_role("button", name="Lưu Bảo Mật", exact=False)
    assert not failed_save.is_disabled() and failed_save.get_attribute("aria-busy") != "true"
    assert all(not control.is_disabled() for control in body.locator("input, select").all()), "Failed Save keeps credential inputs disabled"
    assert not body.get_by_role("button", name="Hủy", exact=True).is_disabled()
    assert not body.get_by_role("button", name="Quay lại danh sách", exact=True).is_disabled()
    assert not page.get_by_role("button", name="Close credentials", exact=True).is_disabled()
    assert name.input_value() == "Edited Test Credential" and body.get_by_placeholder("Test token").input_value() == "only-test-value"
    assert not body.get_by_text("Đã lưu thành công!", exact=True).count()
    assert page.evaluate("!window.testCredentials.some(c=>c.name==='Edited Test Credential')")
    page.evaluate("window.testBackend.credentialFail=false")
    body.get_by_role("button", name="Lưu Bảo Mật", exact=False).click()
    body.get_by_text("Edited Test Credential", exact=True).wait_for()
    delete = body.get_by_role("button", name="Delete credential Edited Test Credential", exact=True)
    semantic(delete, "rose-600")
    delete.click()
    body.get_by_text("Edited Test Credential", exact=True).wait_for(state="detached")
    assert page.evaluate("window.testBackend.credentialDeleteCalls.length") == 1
    page.get_by_role("button", name="Close credentials", exact=True).click()
    assert not body.count()
    checks.append("Credential create/cancel/save/edit/delete/close work; pending Save is disabled and busy with one backend call. Inputs, type, Back, Cancel, and Close are disabled during persistence. Failure retains the editor payload, restores controls, and supports retry without false success.")


def dense_scrolling(page, checks):
    scroll_region(page, "Workflow list", checks)
    phase3.open_workflow(page)
    assert page.locator(".react-flow").evaluate("el=>getComputedStyle(el).scrollbarWidth") == "auto"
    assert page.locator("body").evaluate("el=>getComputedStyle(el).scrollbarWidth") == "auto"
    catalog_before = geometry(page)
    scroll_region(page, "Node catalog list", checks)
    catalog = page.get_by_role("region", name="Node catalog list", exact=True)
    catalog.focus()
    for _ in range(18): page.keyboard.press("ArrowDown")
    assert catalog.evaluate("el=>el.scrollTop") > 0, "Catalog roving selection does not scroll into view"
    assert geometry(page) == catalog_before
    page.locator('.react-flow__node[data-id="b"]').click()
    buttons(page, "PropertyPanel parameters and footer", checks, page.locator('aside[aria-label="Right Dock (Node Details)"]'))
    semantic(page.get_by_role("button", name="Apply Changes", exact=True), "indigo-600")
    semantic(page.get_by_role("button", name="Cancel", exact=True), "slate-900")
    scroll_region(page, "Node parameters", checks)
    page.get_by_placeholder("Test URL").fill("https://example.test/phase4")
    page.get_by_role("button", name="Apply Changes", exact=True).click()
    assert next(n for n in phase3.export(page)["nodes"] if n["id"] == "b")["parameters"]["url"] == "https://example.test/phase4"
    page.get_by_role("button", name="Test workflow", exact=True).click()
    page.wait_for_function("Boolean(window.testBackend.resolveRun)")
    page.evaluate("window.testBackend.resolveRun('success')")
    page.get_by_role("region", name="Execution output JSON", exact=True).wait_for()
    # The existing run fixture returns empty packets. Supply the dense result at the fake trust boundary.
    page.get_by_role("button", name="Close execution output", exact=True).click()
    page.evaluate("window.go.main.App.RunWorkflow=async()=>structuredClone(window.testResult)")
    page.get_by_role("button", name="Test workflow", exact=True).click()
    page.get_by_role("region", name="Execution output JSON", exact=True).wait_for()
    scroll_region(page, "Execution output JSON", checks, horizontal=True)
    page.get_by_role("button", name="Output Data", exact=True).click()
    page.set_viewport_size({"width": 1440, "height": 450})
    page.wait_for_timeout(350)
    scroll_region(page, "Node output", checks)
    scroll_region(page, "Node execution logs", checks)
    scroll_region(page, "Node output JSON", checks, horizontal=True)
    buttons(page, "PropertyPanel output", checks, page.locator('aside[aria-label="Right Dock (Node Details)"]'))
    page.set_viewport_size({"width": 1440, "height": 900})
    phase3.back(page)
    page.locator("nav").get_by_role("button", name="Credentials", exact=True).click()
    scroll_region(page, "Credential list", checks)
    page.get_by_role("button", name="New Credential", exact=True).click()
    scroll_region(page, "Credential details", checks)
    body = page.get_by_role("region", name="Credential details", exact=True)
    body.get_by_role("button", name="Tạo Mới", exact=True).click()
    scroll_region(page, "Credential details", checks)
    page.get_by_role("button", name="Close credentials", exact=True).click()
    page.locator("nav").get_by_role("button", name="Executions", exact=True).click()
    scroll_region(page, "Execution list", checks)
    page.get_by_role("button", name="Inspect", exact=True).first.click()
    page.get_by_role("button", name="Close execution details", exact=True).wait_for()
    buttons(page, "Execution detail modal", checks, page.get_by_role("region", name="Execution details", exact=True).locator(".."))
    scroll_region(page, "Execution details", checks)
    scroll_region(page, "Execution node output JSON", checks, locator=page.get_by_role("region", name="Execution node output JSON", exact=True).first, horizontal=True)
    page.get_by_role("button", name="Close", exact=True).click()
    assert not page.get_by_role("region", name="Execution details", exact=True).count()
    page.get_by_role("button", name="Inspect", exact=True).first.click()
    page.get_by_role("button", name="Close execution details", exact=True).click()
    assert not page.get_by_role("region", name="Execution details", exact=True).count()
    assert page.evaluate("window.testBackend.inspectCalls") == 2
    checks.append("All requested dense regions support scoped scroll styles, mouse wheel, PageDown, and ArrowDown. JSON regions also support ArrowRight. No scrolling changes canvas transform or dock size.")


def save_and_live_data(page, checks):
    phase3.failure_feedback(page, checks)
    save = page.get_by_role("button", name="Save workflow", exact=True)
    page.evaluate("window.testBackend.saveDelay=true")
    save.click()
    page.wait_for_timeout(100)
    assert save.is_disabled() and save.get_attribute("aria-busy") == "true"
    before = page.evaluate("window.testBackend.saveCalls.length")
    save.evaluate("el=>el.click()")
    assert page.evaluate("window.testBackend.saveCalls.length") == before
    buttons(page, "Header pending Save", checks, page.locator("header"))
    page.evaluate("window.testBackend.saveDelay=false;window.testBackend.resolveSave()")
    page.get_by_role("button", name="Save workflow", exact=True).wait_for(state="visible")
    current = phase3.export(page)
    assert next(n for n in current["nodes"] if n["id"] == "b")["parameters"]["url"] == "https://example.test/live"
    checks.append("The migrated real Header keeps applied live parameters and blocks loading clicks with aria-busy.")


def main():
    SHOTS.mkdir(exist_ok=True)
    results = []
    selected = os.environ.get("DESKMATION_TEST_CASE")
    tests = (button_contract, header_layout_menu, dashboard_actions, credentials_actions, dense_scrolling,
             save_and_live_data, phase3.execution_toggle, phase3.phase2_regression)
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path=phase3.CHROME, headless=True, args=["--no-sandbox"])
        for test in tests:
            if selected and test.__name__ not in selected.split(","): continue
            context = browser.new_context(viewport={"width": 1440, "height": 900}, accept_downloads=True)
            context.add_init_script(MOCK)
            context.grant_permissions(["clipboard-read", "clipboard-write"])
            page = context.new_page()
            page.set_default_timeout(6500)
            errors, dialogs, checks = [], [], []
            page.test_dialogs = dialogs
            page.on("pageerror", lambda error: errors.append(str(error)))
            page.on("dialog", lambda dialog: (dialogs.append(dialog.message), dialog.accept()))
            try:
                page.goto(URL)
                page.get_by_role("heading", name="Workflows", exact=True).wait_for()
                test(page, checks)
                assert not errors, errors
                result = {"case": test.__name__, "status": "PASS", "checks": checks, "page_errors": errors, "dialogs": dialogs}
            except Exception as error:
                page.screenshot(path=str(SHOTS / f"{test.__name__}-failure.png"))
                result = {"case": test.__name__, "status": "FAIL", "checks": checks, "error": str(error),
                          "traceback": traceback.format_exc(), "page_errors": errors, "dialogs": dialogs}
            results.append(result)
            print(json.dumps(result, ensure_ascii=False), flush=True)
            context.close()
        browser.close()
    assert results, "Unknown browser case"
    path = OUTPUT / "browser_results.json"
    combined = results
    if selected and path.exists(): combined = [r for r in json.loads(path.read_text()) if r["case"] not in selected.split(",")] + results
    path.write_text(json.dumps(combined, indent=2, ensure_ascii=False) + "\n")
    raise SystemExit(0 if all(r["status"] == "PASS" for r in results) else 1)


if __name__ == "__main__":
    main()
