#!/usr/bin/env python3
"""Run real Chromium checks with test-owned storage and a Wails mock."""

import copy
import json
import os
import traceback
from pathlib import Path

from playwright.sync_api import sync_playwright


URL = os.environ.get("DESKMATION_TEST_URL", "http://127.0.0.1:5193")
CHROME = "/home/v25050017/.cache/ms-playwright/chromium-1232/chrome-linux64/chrome"
OUTPUT = Path(__file__).parent
SHOTS = Path("/tmp/deskmation-phase3-browser")


def node(identifier, x, y, kind="httpRequest"):
    return {"id": identifier, "name": identifier, "type": "deskmation." + kind,
            "typeVersion": 1, "position": {"x": x, "y": y},
            "parameters": {"url": "https://example.test/old", "nested": {"list": [1, False, None]}}}


def workflow(identifier, name, nodes, connections=None):
    return {"id": identifier, "name": name, "active": False, "nodes": nodes,
            "connections": connections or {}, "settings": {"testSetting": "keep"}}


EDITABLE = workflow("editable", "Editable Workflow", [node("a", 100, 200, "manualTrigger"), node("b", 450, 200)], {
    "a": {"main": [[{"node": "b", "type": "main", "index": 0}]]},
})
GRAPH = workflow("graph", "Switch IF Graph", [node("switch", 80, 100, "switch"), node("if", 80, 450, "if")] +
                 [node("t" + str(i), 450, i * 145) for i in range(5)], {
    "switch": {"main": [[{"node": "t" + str(i), "type": "main", "index": 0}] for i in range(5)]},
    "if": {"main": [[{"node": "t0", "type": "main", "index": 0}], [{"node": "t1", "type": "main", "index": 0}]]},
})
WORKFLOWS = [EDITABLE, GRAPH, workflow("collision", "Collision Workflow", [node("existing", 100, 100, "manualTrigger")])]
DESCRIPTORS = [
    {"type": "deskmation.manualTrigger", "name": "Manual Trigger", "category": "trigger", "description": "Start", "icon": "Play", "outputs": ["main"]},
    {"type": "deskmation.httpRequest", "name": "HTTP Request", "category": "action", "description": "Request", "icon": "Globe", "outputs": ["main"],
     "properties": [{"name": "url", "displayName": "URL", "type": "string", "placeholder": "Test URL"}]},
    {"type": "deskmation.switch", "name": "Switch", "category": "logic", "description": "Route", "icon": "GitBranch", "outputs": ["0", "1", "2", "3", "4"]},
    {"type": "deskmation.if", "name": "IF", "category": "logic", "description": "Condition", "icon": "GitBranch", "outputs": ["true", "false"]},
]
MOCK = """
window.testWorkflows = %s;
window.testBackend = {saveCalls: [], runCalls: [], cancelCalls: 0, failSave: false, saveDelay: false, runFails: false};
window.go = {main: {App: {
    GetAvailableNodes: async () => %s,
    ListWorkflows: async () => structuredClone(window.testWorkflows),
    GetDefaultWorkflow: async () => structuredClone(window.testWorkflows[0]),
    GetWorkflow: async id => structuredClone(window.testWorkflows.find(w => w.id === id)),
    SaveWorkflow: async wf => {
        window.testBackend.saveCalls.push(structuredClone(wf));
        if (window.testBackend.saveDelay) await new Promise(resolve => window.testBackend.resolveSave = resolve);
        if (window.testBackend.failSave) throw new Error('Test storage error');
        const i = window.testWorkflows.findIndex(w => w.id === wf.id);
        if (i < 0) window.testWorkflows.push(structuredClone(wf)); else window.testWorkflows[i] = structuredClone(wf);
    },
    DeleteWorkflow: async id => {window.testWorkflows = window.testWorkflows.filter(w => w.id !== id);},
    GetCredentialTypes: async () => [], ListCredentials: async () => [],
    IsAutoStartEnabled: async () => false, SetAutoStart: async () => {}, Notify: async () => {},
    ListExecutions: async () => [], HideWindow: async () => {}, QuitApp: async () => {},
    RunWorkflow: async wf => {
        window.testBackend.runCalls.push(structuredClone(wf));
        if (window.testBackend.runFails) throw new Error('Test execution error');
        return await new Promise(resolve => window.testBackend.resolveRun = status => resolve({
            executionId: 'test-execution', workflowId: wf.id, status, startedAt: new Date().toISOString(),
            finishedAt: new Date().toISOString(), nodeResults: {},
        }));
    },
    CancelExecution: async () => {window.testBackend.cancelCalls++; window.testBackend.resolveRun('cancelled');},
}}};
""" % (json.dumps(WORKFLOWS), json.dumps(DESCRIPTORS))


def center(locator):
    box = locator.bounding_box()
    assert box, "Element is not visible"
    return box["x"] + box["width"] / 2, box["y"] + box["height"] / 2


def drag(page, start, finish):
    page.mouse.move(*start)
    page.mouse.down()
    page.mouse.move(*finish, steps=12)
    page.mouse.up()
    page.wait_for_timeout(200)


def viewport(page):
    return page.locator(".react-flow__viewport").evaluate("el => {const m = new DOMMatrixReadOnly(getComputedStyle(el).transform); return {x:m.e,y:m.f,zoom:m.a};}")


def open_workflow(page, name="Editable Workflow"):
    page.get_by_text(name, exact=True).click()
    page.locator(".react-flow").wait_for()
    page.wait_for_timeout(400)


def back(page):
    page.get_by_role("button", name="Back to workflows", exact=True).click()
    page.locator(".react-flow").wait_for(state="detached")


def menu(page, action=None):
    page.locator('header button[aria-haspopup="menu"]').click()
    page.get_by_role("menu").wait_for()
    if action:
        page.get_by_role("menuitem", name=action, exact=False).click()
        page.get_by_role("menu").wait_for(state="detached")


def export(page):
    with page.expect_download() as event:
        menu(page, "Export")
    download = event.value
    assert download.suggested_filename.endswith(".json"), download.suggested_filename
    return json.loads(Path(download.path()).read_text())


def import_json(page, data):
    menu(page)
    with page.expect_file_chooser() as event:
        page.get_by_role("menuitem", name="Import", exact=False).click()
    page.get_by_role("menu").wait_for(state="detached")
    text = data if isinstance(data, str) else json.dumps(data)
    event.value.set_files({"name": "challenge.json", "mimeType": "application/json", "buffer": text.encode()})
    page.wait_for_timeout(200)


def state(page):
    return page.evaluate("() => ({workflows: structuredClone(window.testWorkflows), saves: window.testBackend.saveCalls.length})")


def live_edit(page):
    page.locator('header input[type="text"]').fill("Unsaved Live Workflow")
    card = page.locator('[draggable="true"]').filter(has=page.get_by_text("HTTP Request", exact=True))
    card.click()
    added = page.locator('.react-flow__node:not([data-id="a"]):not([data-id="b"])')
    added_id = added.get_attribute("data-id")
    page.locator('.react-flow__node[data-id="b"]').click()
    page.get_by_placeholder("Test URL").fill("https://example.test/live")
    page.get_by_role("button", name="Apply Changes", exact=True).click()
    point = center(page.locator('.react-flow__node[data-id="b"]'))
    drag(page, point, (point[0] + 55, point[1] + 30))
    return added_id


def header_menu_dashboard(page, checks):
    page.get_by_role("button", name="Credentials", exact=True).click()
    page.get_by_role("heading", name="Credentials", exact=True).wait_for()
    page.get_by_role("button", name="Settings", exact=True).click()
    page.get_by_role("heading", name="Settings & System", exact=True).wait_for()
    page.get_by_role("button", name="Workflows", exact=False).click()
    open_workflow(page)
    header = page.locator("header")
    assert "Credentials" not in header.inner_text() and "Settings" not in header.inner_text()
    checks.append("Dashboard Credentials and Settings remain accessible; Header has workflow actions")
    trigger = page.locator('header button[aria-haspopup="menu"]')
    menu(page)
    assert len(page.get_by_role("menuitem").all()) == 4
    assert "Credentials" not in page.get_by_role("menu").inner_text()
    page.keyboard.press("Escape")
    assert page.get_by_role("menu").count() == 0
    assert trigger.evaluate("el => el === document.activeElement")
    trigger.focus()
    page.keyboard.press("ArrowDown")
    page.get_by_role("menu").wait_for()
    assert page.get_by_role("menuitem").first.evaluate("el => el === document.activeElement")
    page.keyboard.press("End")
    assert page.get_by_role("menuitem").last.evaluate("el => el === document.activeElement")
    page.keyboard.press("Home")
    page.keyboard.press("ArrowDown")
    assert page.get_by_role("menuitem").nth(1).evaluate("el => el === document.activeElement")
    page.keyboard.press("Escape")
    menu(page)
    header.locator('input[type="text"]').click()
    assert page.get_by_role("menu").count() == 0
    menu(page, "Rename")
    name = header.locator('input[type="text"]')
    assert name.evaluate("el => el === document.activeElement && el.selectionStart === 0 && el.selectionEnd === el.value.length")
    name.fill("L" * 300)
    for width in (800, 1024, 1440):
        page.set_viewport_size({"width": width, "height": 900})
        measurements = header.evaluate("el => ({width:el.clientWidth, scroll:el.scrollWidth, buttons:[...el.querySelectorAll('button')].map(b=>({left:b.getBoundingClientRect().left,right:b.getBoundingClientRect().right}))})")
        assert measurements["scroll"] <= measurements["width"], measurements
        assert all(b["left"] >= 0 and b["right"] <= width for b in measurements["buttons"]), measurements
        page.screenshot(path=str(SHOTS / f"header-{width}.png"))
    checks.append("Menu supports selection, Escape, outside click, arrow/Home/End navigation, focus return, and Rename focus")
    checks.append("Header stays within 800, 1024, and 1440 pixels with a 300-character workflow name")


def live_export_duplicate_save(page, checks):
    open_workflow(page)
    added_id = live_edit(page)
    before = state(page)
    exported = export(page)
    assert exported["name"] == "Unsaved Live Workflow"
    assert len(exported["nodes"]) == 3 and any(n["id"] == added_id for n in exported["nodes"])
    changed = next(n for n in exported["nodes"] if n["id"] == "b")
    assert changed["parameters"]["url"] == "https://example.test/live"
    assert changed["position"] != EDITABLE["nodes"][1]["position"]
    assert exported["connections"] == EDITABLE["connections"]
    assert exported["settings"] == EDITABLE["settings"]
    assert state(page) == before
    checks.append("JSON download includes live name, added nodes, dragged positions, applied parameters, settings, and connections without saving")
    menu(page, "Duplicate")
    page.wait_for_timeout(150)
    calls = page.evaluate("window.testBackend.saveCalls")
    assert len(calls) == 1, calls
    cloned = calls[0]
    assert cloned["id"] != exported["id"] and cloned["name"] == exported["name"] + " (Copy)"
    assert cloned["nodes"] == exported["nodes"] and cloned["connections"] == exported["connections"]
    assert not cloned["active"]
    assert page.locator('header input[type="text"]').input_value() == exported["name"]
    page.get_by_role("button", name="Save workflow", exact=True).click()
    page.locator("header").get_by_text("Saved", exact=True).wait_for()
    assert page.evaluate("window.testWorkflows.find(w=>w.id==='editable').nodes.length") == 3
    checks.append("Duplicate persists live unsaved state under a new ID; Save succeeds and shows Saved")
    back(page)
    open_workflow(page, "Switch IF Graph")
    graph = export(page)
    assert graph["connections"] == GRAPH["connections"], graph["connections"]
    assert graph["nodes"] == GRAPH["nodes"]
    checks.append("Real downloaded graph retains Switch outputs 0–4 and IF outputs 0–1 exactly")


def invalid_imports(page, checks):
    open_workflow(page)
    live_edit(page)
    original = export(page)
    original.pop("updatedAt", None)
    before = state(page)
    variants = ["{broken", "", "null", "[]", "{}", {"nodes": {}}]
    for path, value in [(("nodes",), None), (("nodes",), {}), (("nodes", 0, "position"), None),
                        (("nodes", 0, "position", "x"), "100"), (("nodes", 0, "parameters"), []),
                        (("nodes", 0, "typeVersion"), -1), (("active",), "false"), (("connections",), []),
                        (("connections", "a", "main"), {}), (("connections", "a", "main", 0, 0, "node"), "missing"),
                        (("connections", "a", "main", 0, 0, "index"), -1), (("connections", "a", "main", 0, 0, "index"), 0.5)]:
        malformed = copy.deepcopy(EDITABLE)
        target = malformed
        for key in path[:-1]:
            target = target[key]
        target[path[-1]] = value
        variants.append(malformed)
    duplicates = copy.deepcopy(EDITABLE)
    duplicates["nodes"][1]["id"] = "a"
    variants.append(duplicates)
    bad_source = copy.deepcopy(EDITABLE)
    bad_source["connections"]["missing"] = bad_source["connections"].pop("a")
    variants.append(bad_source)
    for i, variant in enumerate(variants):
        dialog_count = len(page.test_dialogs)
        import_json(page, variant)
        assert len(page.test_dialogs) > dialog_count or page.get_by_role("alert").count(), (i, variant, "No error feedback")
        assert state(page) == before, (i, variant, state(page))
        current = export(page)
        current.pop("updatedAt", None)
        assert current == original, (i, variant, current)
    checks.append(f"{len(variants)} invalid imports show feedback and preserve dirty canvas plus backend state; no save calls")


def valid_imports(page, checks):
    open_workflow(page)
    live_edit(page)
    dirty = export(page)
    new = workflow("new-import", "New Imported Workflow", [node("new-node", 100, 100, "manualTrigger")])
    import_json(page, new)
    assert page.locator('header input[type="text"]').input_value() == new["name"]
    assert page.locator(".react-flow__node").count() == 1
    saved_original = page.evaluate("window.testWorkflows.find(w=>w.id==='editable')")
    assert all(saved_original[key] == dirty[key] for key in ("id", "name", "nodes", "connections", "settings"))
    saved_new = page.evaluate("window.testWorkflows.find(w=>w.id==='new-import')")
    assert all(saved_new[key] == new[key] for key in new)
    checks.append("Valid new-ID import opens the imported canvas and preserves the existing workflow")
    collision = workflow("collision", "Imported Collision", [node("import-node", 100, 100, "manualTrigger")])
    existing = page.evaluate("window.testWorkflows.find(w=>w.id==='collision')")
    import_json(page, collision)
    assert page.evaluate("window.testWorkflows.find(w=>w.id==='collision')") == existing
    result = export(page)
    assert result["id"] not in ("collision", "new-import", "editable", "graph")
    assert result["name"] == collision["name"] and result["nodes"] == collision["nodes"]
    checks.append("A colliding import receives a fresh ID and preserves the stored workflow")
    import_json(page, {"nodes": []})
    assert page.locator(".react-flow__node").count() == 0
    assert export(page)["nodes"] == []
    checks.append("An empty workflow imports with metadata defaults and renders without page errors")


def failure_feedback(page, checks):
    open_workflow(page)
    live_edit(page)
    original = export(page)
    original.pop("updatedAt", None)
    page.evaluate("window.testBackend.failSave = true")
    page.get_by_role("button", name="Save workflow", exact=True).click()
    page.wait_for_timeout(150)
    assert page.locator("header").get_by_text("Saved", exact=True).count() == 0
    assert page.test_dialogs or page.get_by_role("alert").count()
    assert page.evaluate("window.testWorkflows") == WORKFLOWS
    menu(page, "Duplicate")
    page.wait_for_timeout(100)
    assert page.evaluate("window.testWorkflows") == WORKFLOWS
    incoming = workflow("editable", "Failed Same-ID Import", [node("import-node", 0, 0, "manualTrigger")])
    import_json(page, incoming)
    assert page.evaluate("window.testWorkflows") == WORKFLOWS
    current = export(page)
    current.pop("updatedAt", None)
    assert current == original
    checks.append("Save, Duplicate, and same-ID Import backend failures give feedback, keep the dirty canvas, and never show Saved")
    page.evaluate("window.testBackend.failSave=false; window.testBackend.saveDelay=true")
    page.get_by_role("button", name="Save workflow", exact=True).click()
    page.wait_for_timeout(100)
    assert page.locator("header button").filter(has_text="Sav").first.is_disabled()
    page.locator('header input[type="text"]').fill("Changed during save")
    page.evaluate("window.testBackend.resolveSave()")
    page.wait_for_timeout(100)
    assert page.locator('header input[type="text"]').input_value() == "Changed during save"
    assert page.locator("header").get_by_text("Saved", exact=True).count() == 0, "Saved is stale after an edit during persistence"
    checks.append("Save blocks duplicate submissions and retains edits made while persistence is pending")


def execution_toggle(page, checks):
    open_workflow(page)
    live_edit(page)
    page.evaluate("window.testBackend.saveDelay=true")
    page.get_by_role("switch", name="Activate workflow", exact=True).click()
    page.wait_for_timeout(100)
    assert page.get_by_role("switch", name="Activate workflow", exact=True).is_disabled()
    assert page.get_by_role("button", name="Save workflow", exact=True).is_disabled()
    menu(page)
    assert page.get_by_role("menuitem", name="Import", exact=False).is_disabled()
    assert page.get_by_role("menuitem", name="Duplicate", exact=False).is_disabled()
    page.keyboard.press("Escape")
    page.evaluate("window.testBackend.saveDelay=false; window.testBackend.resolveSave()")
    page.wait_for_function("document.querySelector('header [role=\"switch\"]').getAttribute('aria-checked') === 'true'")
    assert page.evaluate("window.testBackend.saveCalls.at(-1).active")
    page.get_by_role("button", name="Test workflow", exact=True).click()
    page.get_by_role("button", name="Stop workflow", exact=True).wait_for()
    assert page.evaluate("window.testBackend.runCalls.at(-1).nodes.length") == 3
    assert page.evaluate("window.testBackend.runCalls.at(-1).name") == "Unsaved Live Workflow"
    page.get_by_role("button", name="Stop workflow", exact=True).click()
    page.get_by_role("button", name="Test workflow", exact=True).wait_for()
    assert page.evaluate("window.testBackend.cancelCalls") == 1
    page.get_by_role("button", name="Test workflow", exact=True).click()
    page.get_by_role("button", name="Stop workflow", exact=True).wait_for()
    page.evaluate("window.testBackend.resolveRun('success')")
    page.get_by_role("button", name="Test workflow", exact=True).wait_for()
    page.evaluate("window.testBackend.runFails=true")
    page.get_by_role("button", name="Test workflow", exact=True).click()
    page.get_by_role("button", name="Test workflow", exact=True).wait_for()
    checks.append("Active persists live state and blocks overlapping Save/Import/Duplicate; Test sends live workflow; Stop cancels; success and failure restore Test")


def file_boundaries(page, checks):
    open_workflow(page)
    original = state(page)
    menu(page)
    with page.expect_file_chooser() as event:
        page.get_by_role("menuitem", name="Import", exact=False).click()
    event.value.set_files([])
    page.wait_for_timeout(100)
    assert state(page) == original
    assert page.locator('.react-flow__node').count() == 2
    checks.append("Cancelling the browser file chooser does not alter work or save")
    page.evaluate("() => {File.prototype.text = async () => {throw new Error('Test read error');};}")
    import_json(page, EDITABLE)
    assert state(page) == original
    assert page.test_dialogs or page.get_by_role("alert").count()
    checks.append("File.text read error gives feedback and preserves work")


def special_id_roundtrip(page, checks):
    open_workflow(page)
    special = workflow("special", "Special IDs", [node("__proto__", 50, 100, "switch"),
                       node("constructor", 450, 100), node("toString", 800, 100)], {
        "__proto__": {"main": [[], [], [], [], [{"node": "constructor", "type": "auxiliary", "index": 2}]]},
        "constructor": {"secondary": [[{"node": "toString", "type": "main", "index": 1}]]},
    })
    import_json(page, special)
    downloaded = export(page)
    assert downloaded["nodes"] == special["nodes"]
    assert downloaded["connections"] == special["connections"], downloaded["connections"]
    page.get_by_role("button", name="Save workflow", exact=True).click()
    page.locator("header").get_by_text("Saved", exact=True).wait_for()
    back(page)
    open_workflow(page, "Special IDs")
    assert export(page)["connections"] == special["connections"]
    checks.append("Imported special node IDs, sparse output 4, source/target types, and target indices survive download, Save, and reopen")


def delayed_file_read(page, checks):
    open_workflow(page)
    live_edit(page)
    page.evaluate("""() => {const read = File.prototype.text; File.prototype.text = async function() {
        const content = await read.call(this);
        return await new Promise(resolve => window.resolveFileRead = () => resolve(content));
    };}""")
    incoming = workflow("delayed-import", "Delayed Imported Workflow", [node("imported", 100, 100, "manualTrigger")])
    import_json(page, incoming)
    assert page.evaluate("window.testBackend.saveCalls.length") == 0
    page.locator('header input[type="text"]').fill("Draft changed during file read")
    position = center(page.locator('.react-flow__node[data-id="b"]'))
    drag(page, position, (position[0] + 40, position[1] + 20))
    current = export(page)
    page.evaluate("window.resolveFileRead()")
    page.wait_for_function("document.querySelector('header input[type=text]').value === 'Delayed Imported Workflow'")
    saved = page.evaluate("window.testWorkflows.find(w=>w.id==='editable')")
    assert all(saved[key] == current[key] for key in ("name", "nodes", "connections", "settings")), (saved, current)
    checks.append("Edits made during delayed File.text are persisted as the latest draft before the imported workflow opens")


def phase2_regression(page, checks):
    open_workflow(page)
    initial = viewport(page)
    assert 0.2 <= initial["zoom"] <= 0.9
    pane = page.locator(".react-flow__pane").bounding_box()
    drag(page, (pane["x"] + 30, pane["y"] + 30), (pane["x"] + 130, pane["y"] + 90))
    moved = viewport(page)
    assert moved != initial
    back(page)
    open_workflow(page)
    restored = viewport(page)
    assert all(abs(restored[k] - moved[k]) < 0.001 for k in moved)
    page.get_by_role("button", name="Close catalog", exact=False).click()
    page.wait_for_timeout(350)
    wide = page.locator(".react-flow").bounding_box()["width"]
    page.get_by_role("button", name="Expand Right Dock", exact=True).click()
    page.wait_for_timeout(350)
    assert page.locator(".react-flow").bounding_box()["width"] < wide
    page.locator('.react-flow__node[data-id="b"]').click()
    page.keyboard.press("Delete")
    page.wait_for_timeout(100)
    assert page.locator(".react-flow__node").count() == 1 and page.locator(".react-flow__edge").count() == 0
    page.get_by_role("button", name="Cancel", exact=True).click()
    source = center(page.locator('.react-flow__node[data-id="a"] .react-flow__handle.source'))
    pane = page.locator(".react-flow__pane").bounding_box()
    drag(page, source, (pane["x"] + 680, pane["y"] + 580))
    page.locator('[aria-label="Right Dock (Node Catalog)"]').wait_for()
    page.locator('[draggable="true"]').filter(has=page.get_by_text("HTTP Request", exact=True)).click()
    page.wait_for_function("document.querySelectorAll('.react-flow__node').length === 2 && document.querySelectorAll('.react-flow__edge').length === 1")
    assert page.locator(".react-flow__node").count() == 2 and page.locator(".react-flow__edge").count() == 1
    current = export(page)
    assert len(current["connections"]["a"]["main"][0]) == 1
    checks.append("Phase 2 fit, pan/restore, dock collapse, Delete cleanup, and connect-to-create remain functional")


def main():
    SHOTS.mkdir(exist_ok=True)
    results = []
    selected = os.environ.get("DESKMATION_TEST_CASE")
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path=CHROME, headless=True, args=["--no-sandbox"])
        for test in (header_menu_dashboard, live_export_duplicate_save, invalid_imports, valid_imports,
                     failure_feedback, execution_toggle, file_boundaries, special_id_roundtrip, delayed_file_read, phase2_regression):
            if selected and test.__name__ != selected:
                continue
            context = browser.new_context(viewport={"width": 1440, "height": 900}, accept_downloads=True)
            context.add_init_script(MOCK)
            page = context.new_page()
            page.set_default_timeout(6000)
            errors, dialogs, checks = [], [], []
            page.test_dialogs = dialogs
            page.on("pageerror", lambda error: errors.append(str(error)))
            page.on("dialog", lambda dialog: (dialogs.append(dialog.message), dialog.accept()))
            try:
                page.goto(URL)
                test(page, checks)
                assert not errors, errors
                result = {"case": test.__name__, "status": "PASS", "checks": checks, "page_errors": errors, "dialogs": dialogs}
            except Exception as error:
                page.screenshot(path=str(SHOTS / (test.__name__ + "-failure.png")))
                result = {"case": test.__name__, "status": "FAIL", "checks": checks, "error": str(error),
                          "traceback": traceback.format_exc(), "page_errors": errors, "dialogs": dialogs}
            results.append(result)
            print(json.dumps(result, ensure_ascii=False), flush=True)
            context.close()
        browser.close()
    assert results, "Unknown browser case"
    result_path = OUTPUT / "browser_results.json"
    combined = results
    if selected and result_path.exists():
        combined = [row for row in json.loads(result_path.read_text()) if row["case"] != selected] + results
    result_path.write_text(json.dumps(combined, indent=2, ensure_ascii=False) + "\n")
    raise SystemExit(0 if all(r["status"] == "PASS" for r in results) else 1)


if __name__ == "__main__":
    main()
