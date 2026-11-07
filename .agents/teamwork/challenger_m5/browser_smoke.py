#!/usr/bin/env python3
"""Check the production UI with isolated Chromium contexts and test-owned Wails data."""

import copy
import importlib.util
import json
import os
import traceback
from pathlib import Path

from playwright.sync_api import sync_playwright

OUTPUT = Path(__file__).parent
spec = importlib.util.spec_from_file_location("phase4", OUTPUT.parent / "challenger_m4/browser_smoke.py")
phase4 = importlib.util.module_from_spec(spec)
spec.loader.exec_module(phase4)
phase3 = phase4.phase3
URL = os.environ.get("DESKMATION_TEST_URL", "http://127.0.0.1:5195")
SHOTS = Path("/tmp/deskmation-m5-browser")
phase4.SHOTS = phase3.SHOTS = SHOTS
MOCK = phase4.MOCK


def settled_scroll_region(page, name, checks, locator=None, horizontal=False):
    region = locator or page.get_by_role("region", name=name, exact=True)
    region.scroll_into_view_if_needed()
    region.evaluate("el=>el.scrollTo({top:0,left:0,behavior:'instant'})")
    before = phase4.geometry(page)
    info = region.evaluate("el=>{const s=getComputedStyle(el);return {height:el.clientHeight,total:el.scrollHeight,width:el.clientWidth,totalWidth:el.scrollWidth,tabIndex:el.tabIndex,classes:el.className,overflowY:s.overflowY,scrollbarWidth:s.scrollbarWidth};}")
    assert "custom-scrollbar" in info["classes"] and info["tabIndex"] == 0
    assert info["total"] > info["height"] + 20 and info["overflowY"] in ("auto", "scroll")
    assert info["scrollbarWidth"] == "thin"
    movement = {}
    region.hover(position={"x": 4, "y": 4})
    page.mouse.wheel(0, 400)
    page.wait_for_function("el=>el.scrollTop>0", arg=region.element_handle(), timeout=2000)
    page.wait_for_timeout(250)
    movement["wheel"] = region.evaluate("el=>el.scrollTop")
    for key, count in (("PageDown", 1), ("ArrowDown", 18 if name == "Node catalog list" else 1)):
        region.evaluate("el=>el.scrollTo({top:0,left:0,behavior:'instant'})")
        region.focus()
        assert region.evaluate("el=>el===document.activeElement")
        for _ in range(count):
            page.keyboard.press(key)
        page.wait_for_function("el=>el.scrollTop>0", arg=region.element_handle(), timeout=2000)
        page.wait_for_timeout(250)
        movement[key] = region.evaluate("el=>el.scrollTop")
    if horizontal:
        assert info["totalWidth"] > info["width"]
        region.evaluate("el=>el.scrollTo({top:el.scrollTop,left:0,behavior:'instant'})")
        region.focus()
        page.keyboard.press("ArrowRight")
        page.wait_for_function("el=>el.scrollLeft>0", arg=region.element_handle(), timeout=2000)
        page.wait_for_timeout(250)
        movement["ArrowRight"] = region.evaluate("el=>el.scrollLeft")
    assert phase4.geometry(page) == before, (name, "Scrolling changed canvas/dock")
    if name in ("Workflow list", "Node catalog list", "Execution list"):
        text = {"Workflow list": "Dense Workflow 69", "Node catalog list": "Dense Action 79", "Execution list": "Dense Execution 29"}[name]
        region.evaluate("el=>el.scrollTo({top:el.scrollHeight,left:0,behavior:'instant'})")
        reach = page.get_by_text(text, exact=True).evaluate("el=>{const p=el.closest('[role=region]').getBoundingClientRect();const r=el.getBoundingClientRect();return {top:r.top,bottom:r.bottom,parentTop:p.top,parentBottom:p.bottom};}")
        assert reach["top"] >= reach["parentTop"] and reach["bottom"] <= reach["parentBottom"]
        checks.append({"last_row_reachable": name, "geometry": reach})
        region.evaluate("el=>el.scrollTo({top:0,left:0,behavior:'instant'})")
    checks.append({"scroll": name, **info, **movement})


phase4.scroll_region = settled_scroll_region


def snapshot(page):
    value = phase3.export(page)
    return {key: value.get(key) for key in ("id", "name", "active", "nodes", "connections", "settings")}


def card(page, name="HTTP Request"):
    return page.locator('[draggable="true"]').filter(has=page.get_by_text(name, exact=True))


def node_element(page, identifier):
    return page.locator('.react-flow__node[data-id=' + json.dumps(identifier, ensure_ascii=False) + ']')


def pane_point(page, x=0.8, y=0.8):
    box = page.locator(".react-flow__pane").bounding_box()
    return box["x"] + box["width"] * x, box["y"] + box["height"] * y


def open_pending(page, identifier="a"):
    source = phase3.center(node_element(page, identifier).locator('.react-flow__handle.source').first)
    phase3.drag(page, source, pane_point(page))
    page.locator('[aria-label="Right Dock (Node Catalog)"]').wait_for()


def click_after_pan(page, checks):
    phase3.open_workflow(page)
    before = snapshot(page)
    phase3.drag(page, pane_point(page, 0.03, 0.03), pane_point(page, 0.88, 0.55))
    moved = phase3.viewport(page)
    phase3.back(page)
    phase3.open_workflow(page)
    assert all(abs(phase3.viewport(page)[key] - moved[key]) < 0.001 for key in moved)
    card(page).click()
    added = [n for n in snapshot(page)["nodes"] if n["id"] not in {n["id"] for n in before["nodes"]}]
    assert len(added) == 1
    bounds = node_element(page, added[0]["id"]).bounding_box()
    canvas = page.locator(".react-flow").bounding_box()
    assert bounds and canvas["x"] <= bounds["x"] < canvas["x"] + canvas["width"] and canvas["y"] <= bounds["y"] < canvas["y"] + canvas["height"], {"node": bounds, "canvas": canvas, "viewport": moved, "position": added[0]["position"]}
    checks.append("Click after a large pan and reopen creates one visible node in the current viewport.")


def delete_selected_details(page, checks):
    phase3.open_workflow(page)
    node_element(page, "b").click()
    page.locator('[aria-label="Right Dock (Node Details)"]').wait_for()
    page.keyboard.press("Delete")
    node_element(page, "b").wait_for(state="detached")
    assert page.locator('.react-flow__edge').count() == 0
    assert page.locator('[aria-label="Right Dock (Node Details)"]').count() == 0, "Details still edits a deleted node."
    page.locator('[aria-label="Right Dock (Node Catalog)"]').wait_for()
    assert len(snapshot(page)["nodes"]) == 1
    checks.append("Deleting the selected node clears Details, selection, and its edges.")


def pending_source_deleted(page, checks):
    phase3.open_workflow(page)
    node_element(page, "a").click()
    open_pending(page)
    node_element(page, "a").focus()
    page.keyboard.press("Delete")
    node_element(page, "a").wait_for(state="detached")
    card(page).click()
    current = snapshot(page)
    ids = {node["id"] for node in current["nodes"]}
    assert all(source in ids and all(target["node"] in ids for slots in types.values() for targets in slots for target in targets) for source, types in current["connections"].items()), current["connections"]
    assert not current["connections"], "A later Add retained the deleted source connection."
    checks.append("Deleting a pending source prevents orphan edges on a later Add.")


def pending_cancelled_dock(page, checks):
    phase3.open_workflow(page)
    for action in ("escape", "collapse"):
        before = snapshot(page)
        open_pending(page)
        if action == "escape":
            page.keyboard.press("Escape")
        else:
            page.get_by_role("button", name="Close catalog", exact=True).click()
        if page.get_by_role("button", name="Expand Right Dock", exact=True).count():
            page.get_by_role("button", name="Expand Right Dock", exact=True).click()
        card(page).click()
        after = snapshot(page)
        assert len(after["nodes"]) == len(before["nodes"]) + 1
        assert after["connections"] == before["connections"], f"{action} retained a pending source."
    checks.append("Escape and dock collapse cancel pending creation before a later Add.")


def pending_save_edits(page, checks):
    phase3.open_workflow(page)
    original = snapshot(page)
    page.evaluate("window.testBackend.saveDelay=true")
    save = page.get_by_role("button", name="Save workflow", exact=True)
    save.click()
    page.wait_for_function("window.testBackend.saveCalls.length===1")
    for control in (save, page.get_by_role("button", name="Back to workflows", exact=True), page.get_by_role("switch", name="Activate workflow", exact=True)):
        assert control.is_disabled()
        control.evaluate("el=>el.click()")
    phase3.menu(page)
    for action in ("Import", "Duplicate"):
        control = page.get_by_role("menuitem", name=action, exact=False)
        assert control.is_disabled()
        control.evaluate("el=>el.click()")
    page.keyboard.press("Escape")
    assert page.evaluate("window.testBackend.saveCalls.length") == 1
    card(page).click()
    node_element(page, "b").click()
    page.get_by_placeholder("Test URL").fill("https://example.test/m5-pending")
    page.get_by_role("button", name="Apply Changes", exact=True).click()
    position = phase3.center(node_element(page, "b"))
    phase3.drag(page, position, (position[0] + 50, position[1] + 25))
    page.locator('header input[type="text"]').fill("Pending edits stay current")
    current = snapshot(page)
    assert len(current["nodes"]) == 3 and current != original
    page.evaluate("window.testBackend.saveDelay=false;window.testBackend.resolveSave()")
    page.wait_for_timeout(100)
    assert not page.locator("header").get_by_text("Saved", exact=True).count()
    assert snapshot(page) == current
    save.click()
    page.locator("header").get_by_text("Saved", exact=True).wait_for()
    phase3.back(page)
    phase3.open_workflow(page, current["name"])
    assert snapshot(page) == current
    checks.append("Pending Save blocks second writes; later name, position, node, and parameter edits survive completion, retry, and reopen.")


def diverse_roundtrips(page, checks):
    phase3.open_workflow(page)
    variants = (("m5 space / : [ ]", "node space / : [ ]", "target Việt 😀", "custom.queue/v2"),
                ("m5-unicode-Δ", "__proto__", "constructor", "deskmation.httpRequest"),
                ("m5-punctuation", "a-0-b", "c", "custom.worker"))
    for index, (workflow_id, source_id, target_id, target_type) in enumerate(variants):
        source = phase3.node(source_id, -120, 70, "switch")
        source["name"] = "Route Việt 😀 " + str(index)
        target = phase3.node(target_id, 430, 80)
        target["type"] = target_type
        target["name"] = "Name with / : [ ] and Unicode Δ"
        target["credentials"] = {"customAuth": "fixture-credential"}
        target["disabled"] = True
        connections = {source_id: {"main": [[], [], [], [], [{"node": target_id, "type": "auxiliary", "index": 2}]],
                                    "custom lane": [[{"node": target_id, "type": "main", "index": 1}]]}}
        incoming = phase3.workflow(workflow_id, "Diverse workflow " + str(index), [source, target], connections)
        phase3.import_json(page, incoming)
        first = snapshot(page)
        assert all(first[key] == incoming[key] for key in incoming)
        assert page.locator('.react-flow__node').count() == 2
        assert node_element(page, source_id).locator('.react-flow__handle.source').count() == 5
        phase3.menu(page, "Duplicate")
        page.wait_for_function("window.testBackend.saveCalls.at(-1).name.endsWith('(Copy)')")
        clone = json.loads(page.evaluate("JSON.stringify(window.testBackend.saveCalls.at(-1))"))
        assert clone["id"] != first["id"] and not clone["active"]
        assert clone["nodes"] == first["nodes"] and clone["connections"] == connections, {"clone": clone, "first": first, "expectedConnections": connections}
        assert snapshot(page) == first
        page.get_by_role("button", name="Save workflow", exact=True).click()
        page.locator("header").get_by_text("Saved", exact=True).wait_for()
        phase3.back(page)
        phase3.open_workflow(page, first["name"])
        assert snapshot(page) == first
        phase3.import_json(page, incoming)
        second = snapshot(page)
        assert second["id"] != first["id"]
        assert all(second[key] == first[key] for key in ("name", "active", "nodes", "connections", "settings"))
    checks.append("Three diverse workflow/node IDs, names, unknown node types, credentials, and sparse typed outputs survive repeated Import, Export, Duplicate, Save, and reopen.")


def placement_drop_and_keyboard(page, checks):
    phase3.open_workflow(page)
    search = page.get_by_role("textbox", name="Search nodes catalog", exact=True)
    count = card(page).count()
    for query in ("HTTP Request", "Request", "deskmation.httpRequest"):
        search.fill(query)
        assert page.locator('[draggable="true"]').count() == 1
    search.fill("no-match-m5")
    page.get_by_text("No nodes found", exact=True).wait_for()
    before = snapshot(page)
    search.press("Enter")
    assert snapshot(page) == before
    search.press("Escape")
    assert search.input_value() == "" and card(page).count() == count
    search.fill("HTTP Request")
    for _ in range(4):
        search.press("Enter")
    current = snapshot(page)
    assert len(current["nodes"]) == len(before["nodes"]) + 4
    assert len({node["id"] for node in current["nodes"]}) == len(current["nodes"])
    added = current["nodes"][len(before["nodes"]):]
    assert len({(n["position"]["x"], n["position"]["y"]) for n in added}) == 4
    search.press("Escape")
    phase3.drag(page, pane_point(page, 0.02, 0.02), pane_point(page, 0.2, 0.12))
    page.get_by_role("button", name="Zoom Out", exact=True).click()
    page.wait_for_timeout(300)
    transform = phase3.viewport(page)
    canvas = page.locator(".react-flow").bounding_box()
    for x, y in ((0.12, 0.16), (0.45, 0.42), (0.82, 0.65)):
        point = pane_point(page, x, y)
        before_ids = {n["id"] for n in snapshot(page)["nodes"]}
        page.locator('.react-flow__pane').dispatch_event("drop", {"clientX": point[0], "clientY": point[1], "dataTransfer": page.evaluate_handle("()=>{const d=new DataTransfer();d.setData('application/deskmation-node','deskmation.httpRequest');return d;}")})
        added = [n for n in snapshot(page)["nodes"] if n["id"] not in before_ids]
        assert len(added) == 1
        expected = {"x": (int(point[0]) - canvas["x"] - transform["x"]) / transform["zoom"], "y": (int(point[1]) - canvas["y"] - transform["y"]) / transform["zoom"]}
        assert all(abs(added[0]["position"][key] - expected[key]) < 0.01 for key in expected), (added[0], expected)
    before = snapshot(page)
    for node_type in ("", "not-a-descriptor"):
        page.locator('.react-flow__pane').dispatch_event("drop", {"clientX": 200, "clientY": 200, "dataTransfer": page.evaluate_handle("type=>{const d=new DataTransfer();d.setData('application/deskmation-node',type);return d;}", node_type)})
    page.locator('header').dispatch_event("drop", {"dataTransfer": page.evaluate_handle("()=>{const d=new DataTransfer();d.setData('application/deskmation-node','deskmation.httpRequest');return d;}")})
    assert snapshot(page) == before
    checks.append("Name, description, and type searches, empty Enter, Escape, repeated keyboard Add, three projected zoom/pan drops, and invalid/outside drops preserve the catalog and graph.")


def multi_selection_cleanup(page, checks):
    phase3.open_workflow(page, "Switch IF Graph")
    node_element(page, "t0").click()
    page.keyboard.down("Control")
    node_element(page, "t1").click()
    page.keyboard.up("Control")
    assert node_element(page, "t0").get_attribute("class").find("selected") >= 0
    assert node_element(page, "t1").get_attribute("class").find("selected") >= 0
    page.keyboard.press("Backspace")
    node_element(page, "t0").wait_for(state="detached")
    node_element(page, "t1").wait_for(state="detached")
    current = snapshot(page)
    assert len(current["nodes"]) == 5 and page.locator('.react-flow__edge').count() == 3
    assert all(t["node"] not in ("t0", "t1") for types in current["connections"].values() for slots in types.values() for targets in slots for t in targets)
    page.get_by_role("button", name="Fit View", exact=True).click()
    page.wait_for_timeout(400)
    assert 0.2 <= phase3.viewport(page)["zoom"] <= 0.9
    checks.append("Ctrl multi-selection and Backspace remove both nodes and four incident edges; Fit View remains clamped.")


def storage_failures(page, checks):
    phase3.open_workflow(page)
    page.locator('header input[type="text"]').fill("Draft with denied storage")
    current = snapshot(page)
    saved = phase3.state(page)
    page.evaluate("()=>{delete window.go.main.App.SaveWorkflow;window.savedSetItem=Storage.prototype.setItem;Storage.prototype.setItem=function(){throw new DOMException('Test quota','QuotaExceededError');};}")
    page.get_by_role("button", name="Save workflow", exact=True).click()
    page.get_by_role("alert").wait_for()
    assert snapshot(page) == current and phase3.state(page) == saved
    phase3.menu(page, "Duplicate")
    phase3.import_json(page, phase3.workflow("denied-import", "Denied import", []))
    assert snapshot(page) == current and phase3.state(page) == saved
    page.get_by_role("button", name="Back to workflows", exact=True).click()
    assert page.locator('.react-flow').count() == 1
    assert snapshot(page) == current
    phase3.drag(page, pane_point(page, 0.04, 0.04), pane_point(page, 0.1, 0.1))
    card(page).click()
    assert len(snapshot(page)["nodes"]) == 3
    page.evaluate("()=>{Storage.prototype.setItem=window.savedSetItem;}")
    checks.append("Quota errors in browser fallback Save, Duplicate, Import, Back, and viewport persistence retain work and keep editing usable.")


def settings_scroll_and_actions(page, checks):
    page.set_viewport_size({"width": 1024, "height": 500})
    page.locator("nav").get_by_role("button", name="Settings", exact=True).click()
    page.get_by_role("heading", name="Settings & System", exact=True).wait_for()
    phase4.scroll_region(page, "Application settings", checks)
    phase4.buttons(page, "Global settings", checks)
    page.evaluate("""Object.assign(window.testBackend,{autoCalls:[],notifyCalls:[],hideCalls:0,quitCalls:0});Object.assign(window.go.main.App,{
      SetAutoStart:async value=>{window.testBackend.autoCalls.push(value);await new Promise(resolve=>window.resolveAuto=resolve);},
      Notify:async(...args)=>window.testBackend.notifyCalls.push(args),HideWindow:()=>window.testBackend.hideCalls++,QuitApp:()=>window.testBackend.quitCalls++});""")
    toggle = page.get_by_role("switch", name="Start with Windows", exact=True)
    toggle.click()
    page.wait_for_function("window.testBackend.autoCalls.length===1")
    assert toggle.is_disabled() and toggle.get_attribute("aria-busy") == "true"
    toggle.evaluate("el=>el.click()")
    assert page.evaluate("window.testBackend.autoCalls.length") == 1
    page.evaluate("window.resolveAuto()")
    page.wait_for_function("document.querySelector('[aria-label=\"Start with Windows\"]').getAttribute('aria-checked')==='true'")
    page.get_by_role("button", name="Test Notification", exact=True).click()
    page.get_by_role("button", name="Sent!", exact=True).wait_for()
    assert page.evaluate("window.testBackend.notifyCalls.length") == 1
    with page.expect_download() as event:
        page.get_by_role("button", name="Export All", exact=False).click()
    data = json.loads(Path(event.value.path()).read_text())
    assert data == page.evaluate("window.testWorkflows")
    page.get_by_role("button", name="Minimize to System Tray", exact=True).click()
    page.get_by_role("button", name="Quit Deskmation", exact=True).click()
    assert page.evaluate("window.testBackend.hideCalls===1 && window.testBackend.quitCalls===1")
    checks.append("Application settings scrolls by wheel, PageDown, and ArrowDown. Autostart blocks pending writes; notification, full export, minimize, and quit call only test-owned methods.")


def empty_catalog_drop(page, checks):
    phase3.open_workflow(page)
    page.get_by_text("Loading node catalog...", exact=True).wait_for()
    before = snapshot(page)
    page.locator('.react-flow__pane').dispatch_event("drop", {"clientX": 220, "clientY": 260, "dataTransfer": page.evaluate_handle("()=>{const data=new DataTransfer();data.setData('application/deskmation-node','not-a-descriptor');return data;}")})
    assert snapshot(page) == before, "The empty catalog accepted an unknown dropped type."
    checks.append("The loading catalog rejects unknown drops without changing previous work.")


def edge_connect_delete(page, checks):
    phase3.open_workflow(page)
    path = page.locator('.react-flow__edge-interaction').first
    point = path.evaluate("el=>{const point=el.getPointAtLength(el.getTotalLength()/2);const screen=new DOMPoint(point.x,point.y).matrixTransform(el.getScreenCTM());return [screen.x,screen.y];}")
    page.mouse.click(*point)
    page.keyboard.press("Delete")
    page.wait_for_function("document.querySelectorAll('.react-flow__edge').length===0")
    assert page.locator('.react-flow__node').count() == 2
    assert not snapshot(page)["connections"]
    source = phase3.center(node_element(page, "a").locator('.react-flow__handle.source'))
    target = phase3.center(node_element(page, "b").locator('.react-flow__handle.target'))
    phase3.drag(page, source, target)
    page.wait_for_function("document.querySelectorAll('.react-flow__edge').length===1")
    assert snapshot(page)["connections"] == phase3.EDITABLE["connections"]
    checks.append("A real edge pointer selection and Delete clear only the edge. Handle-to-handle drag restores the connection.")


def catalog_handles_and_arrows(page, checks):
    phase3.open_workflow(page, "Switch IF Graph")
    search = page.get_by_role("textbox", name="Search nodes catalog", exact=True)
    assert search.evaluate("el=>el===document.activeElement")
    for identifier, labels in (("switch", ["0", "1", "2", "3", "4"]), ("if", ["true", "false"])):
        element = node_element(page, identifier)
        handles = element.locator('.react-flow__handle.source')
        assert handles.count() == len(labels)
        assert handles.evaluate_all("els=>els.map(el=>el.getAttribute('data-handleid'))") == [f"output-{i}" for i in range(len(labels))]
        for label in labels:
            assert element.get_by_text(label, exact=True).count() == 1
    for heading, count in (("Trigger Nodes", 1), ("Action Nodes", 81), ("Logic Nodes", 2)):
        group = page.get_by_text(heading, exact=True).locator('..')
        assert group.get_by_text(str(count), exact=True).count() == 1
    search.fill("deskmation.if")
    before = snapshot(page)
    search.press("ArrowDown")
    search.press("ArrowUp")
    search.press("Enter")
    added = [n for n in snapshot(page)["nodes"] if n["id"] not in {n["id"] for n in before["nodes"]}]
    assert len(added) == 1 and added[0]["type"] == "deskmation.if"
    search.press("Escape")
    assert search.input_value() == ""
    search.press("Escape")
    page.get_by_role("button", name="Expand Right Dock", exact=True).wait_for()
    checks.append("IF and Switch expose descriptor output IDs and labels. Catalog search starts focused, category counts match real cards, arrows/Enter add the filtered node, and Escape clears then closes.")


def denied_viewport_reopen(page, checks):
    page.evaluate("()=>{Storage.prototype.getItem=function(){throw new DOMException('Test denied','SecurityError');};Storage.prototype.setItem=function(){throw new DOMException('Test denied','SecurityError');};}")
    phase3.open_workflow(page)
    initial = snapshot(page)
    assert 0.2 <= phase3.viewport(page)["zoom"] <= 0.9
    phase3.drag(page, pane_point(page, 0.04, 0.04), pane_point(page, 0.18, 0.12))
    card(page).click()
    current = snapshot(page)
    assert len(current["nodes"]) == len(initial["nodes"]) + 1
    phase3.back(page)
    phase3.open_workflow(page)
    assert snapshot(page) == current
    assert 0.2 <= phase3.viewport(page)["zoom"] <= 0.9
    checks.append("Denied viewport storage falls back to clamped fit while graph edits persist and reopen through the test backend.")


def pending_file_second_actions(page, checks):
    phase3.open_workflow(page)
    page.evaluate("()=>{const read=File.prototype.text;File.prototype.text=async function(){const content=await read.call(this);return await new Promise(resolve=>window.resolveFileRead=()=>resolve(content));};}")
    incoming = phase3.workflow("m5-pending-file", "Pending file final", [phase3.node("file-source", 100, 120, "manualTrigger")])
    phase3.import_json(page, incoming)
    page.wait_for_function("Boolean(window.resolveFileRead)")
    card(page).click()
    page.locator('header input[type="text"]').fill("Saved during pending file read")
    current = snapshot(page)
    phase3.menu(page, "Duplicate")
    page.wait_for_function("window.testBackend.saveCalls.length===1")
    clone = json.loads(page.evaluate("JSON.stringify(window.testBackend.saveCalls.at(-1))"))
    assert clone["nodes"] == current["nodes"] and clone["connections"] == current["connections"]
    page.get_by_role("button", name="Save workflow", exact=True).click()
    page.locator("header").get_by_text("Saved", exact=True).wait_for()
    current = snapshot(page)
    page.evaluate("window.resolveFileRead()")
    page.wait_for_function("document.querySelector('header input[type=text]').value==='Pending file final'")
    persisted = json.loads(page.evaluate("JSON.stringify(window.testWorkflows)"))
    original = next(w for w in persisted if w["id"] == "editable")
    assert all(original[key] == current[key] for key in current)
    assert any(w["id"] == clone["id"] for w in persisted)
    assert snapshot(page)["nodes"] == incoming["nodes"]
    checks.append("A pending file read permits a later live Duplicate and Save without losing either workflow; completion saves the latest draft before opening the imported file.")


def numeric_ids_and_repeated_add(page, checks):
    phase3.open_workflow(page)
    incoming = phase3.workflow("m5-numeric-ids", "Large numeric IDs", [phase3.node("node_9007199254740991", 100, 120, "manualTrigger"), phase3.node("node_9007199254740992", 450, 120)])
    phase3.import_json(page, incoming)
    search = page.get_by_role("textbox", name="Search nodes catalog", exact=True)
    search.fill("deskmation.httpRequest")
    for _ in range(4):
        search.press("Enter")
    current = snapshot(page)
    assert len(current["nodes"]) == 6
    assert len({n["id"] for n in current["nodes"]}) == 6
    assert any(n["id"] == "node_9007199254740993" for n in current["nodes"])
    assert len({(n["position"]["x"], n["position"]["y"]) for n in current["nodes"][2:]}) == 4
    checks.append("Valid imported numeric IDs above the safe integer boundary support four keyboard additions with distinct IDs and positions.")


def input_handle_does_not_create(page, checks):
    phase3.open_workflow(page)
    page.get_by_role("button", name="Close catalog", exact=True).click()
    before = snapshot(page)
    source = phase3.center(node_element(page, "b").locator('.react-flow__handle.target'))
    phase3.drag(page, source, pane_point(page))
    assert page.get_by_role("button", name="Expand Right Dock", exact=True).count() == 1
    assert snapshot(page) == before
    page.get_by_role("button", name="Expand Right Dock", exact=True).click()
    card(page).click()
    assert snapshot(page)["connections"] == before["connections"]
    checks.append("Dragging an input handle to empty space leaves the collapsed dock and graph intact; a later Add creates no pending edge.")


def non_overlapping_click_add(page, checks):
    phase3.open_workflow(page)
    for _ in range(4):
        card(page).click()
    page.wait_for_timeout(250)
    rectangles = page.locator('.react-flow__node').evaluate_all("els=>els.map(el=>{const r=el.getBoundingClientRect();return {id:el.dataset.id,left:r.left,right:r.right,top:r.top,bottom:r.bottom,width:r.width,height:r.height};})")
    assert len(rectangles) == 6
    for index, first in enumerate(rectangles):
        for second in rectangles[index + 1:]:
            if first["id"] in ("a", "b") and second["id"] in ("a", "b"):
                continue
            width = min(first["right"], second["right"]) - max(first["left"], second["left"])
            height = min(first["bottom"], second["bottom"]) - max(first["top"], second["top"])
            assert width <= 0.01 or height <= 0.01, {"first": first, "second": second, "overlap": {"width": width, "height": height}}
    checks.append("Four successive catalog clicks create distinct cards without covering existing or newly added cards.")


def phase2_regression(page, checks):
    phase3.open_workflow(page)
    initial = phase3.viewport(page)
    assert 0.2 <= initial["zoom"] <= 0.9
    phase3.drag(page, pane_point(page, 0.03, 0.03), pane_point(page, 0.13, 0.1))
    moved = phase3.viewport(page)
    assert moved != initial
    phase3.back(page)
    phase3.open_workflow(page)
    assert all(abs(phase3.viewport(page)[key] - moved[key]) < 0.001 for key in moved)
    page.get_by_role("button", name="Close catalog", exact=True).click()
    page.wait_for_timeout(350)
    wide = page.locator('.react-flow').bounding_box()["width"]
    page.get_by_role("button", name="Expand Right Dock", exact=True).click()
    page.wait_for_timeout(350)
    assert page.locator('.react-flow').bounding_box()["width"] < wide
    node_element(page, "b").click()
    page.keyboard.press("Delete")
    node_element(page, "b").wait_for(state="detached")
    assert page.locator('.react-flow__edge').count() == 0
    page.locator('[aria-label="Right Dock (Node Catalog)"]').wait_for()
    open_pending(page)
    card(page).click()
    current = snapshot(page)
    assert len(current["nodes"]) == 2 and len(current["connections"]["a"]["main"][0]) == 1
    checks.append("Phase 2 fit, pan/restore, dock collapse, Delete cleanup to catalog, and connect-to-create remain functional.")


def native_catalog_drag(page, checks):
    phase3.open_workflow(page)
    before = snapshot(page)
    canvas = page.locator('.react-flow').bounding_box()
    viewport = phase3.viewport(page)
    target = {"x": canvas["width"] * 0.72, "y": canvas["height"] * 0.72}
    card(page).drag_to(page.locator('.react-flow__pane'), target_position=target)
    current = snapshot(page)
    added = [node for node in current["nodes"] if node["id"] not in {node["id"] for node in before["nodes"]}]
    assert len(added) == 1 and added[0]["type"] == "deskmation.httpRequest"
    expected = {"x": (int(canvas["x"] + target["x"]) - canvas["x"] - viewport["x"]) / viewport["zoom"], "y": (int(canvas["y"] + target["y"]) - canvas["y"] - viewport["y"]) / viewport["zoom"]}
    assert all(abs(added[0]["position"][key] - expected[key]) < 0.01 for key in expected), (added[0], expected)
    assert current["connections"] == before["connections"]
    checks.append("A real mouse drag from the catalog invokes its native DataTransfer handler and creates the selected node at the projected drop point.")


NEW_CASES = (click_after_pan, delete_selected_details, pending_source_deleted, pending_cancelled_dock,
             pending_save_edits, diverse_roundtrips, placement_drop_and_keyboard, multi_selection_cleanup,
             storage_failures, settings_scroll_and_actions, empty_catalog_drop, edge_connect_delete, catalog_handles_and_arrows, denied_viewport_reopen, pending_file_second_actions, numeric_ids_and_repeated_add, input_handle_does_not_create, non_overlapping_click_add, native_catalog_drag)
LEGACY_CASES = (phase3.header_menu_dashboard, phase3.live_export_duplicate_save, phase3.invalid_imports,
                phase3.valid_imports, phase3.failure_feedback, phase3.execution_toggle, phase3.file_boundaries,
                phase3.special_id_roundtrip, phase3.delayed_file_read, phase2_regression,
                phase4.header_layout_menu, phase4.dashboard_actions, phase4.credentials_actions,
                phase4.dense_scrolling, phase4.save_and_live_data)


def main():
    SHOTS.mkdir(exist_ok=True)
    selected = os.environ.get("DESKMATION_TEST_CASE")
    component_fixture = os.environ.get("DESKMATION_BUTTON_FIXTURE") == "1"
    results = []
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path=phase3.CHROME, headless=True, args=["--no-sandbox"])
        for test in ((phase4.button_contract,) if component_fixture else NEW_CASES + LEGACY_CASES):
            if selected and test.__name__ not in selected.split(","):
                continue
            context = browser.new_context(viewport={"width": 1440, "height": 900}, accept_downloads=True)
            context.add_init_script(MOCK + ("window.go.main.App.GetAvailableNodes=async()=>[];" if test is empty_catalog_drop else ""))
            context.grant_permissions(["clipboard-read", "clipboard-write"])
            page = context.new_page()
            page.set_default_timeout(6500)
            errors, dialogs, checks = [], [], []
            page.test_dialogs = dialogs
            page.on("pageerror", lambda error: errors.append(str(error)))
            page.on("dialog", lambda dialog: (dialogs.append(dialog.message), dialog.accept()))
            try:
                page.goto(URL)
                asset = None if component_fixture else page.locator('script[type="module"]').get_attribute("src")
                if not component_fixture:
                    assert asset.startswith("/assets/"), "This check requires a production Vite preview."
                page.get_by_role("heading", name="Workflows", exact=True).wait_for()
                test(page, checks)
                assert not errors, errors
                result = {"case": test.__name__, "status": "PASS", "checks": checks, "page_errors": errors, "dialogs": dialogs}
            except Exception as error:
                page.screenshot(path=str(SHOTS / f"{test.__name__}-failure.png"))
                result = {"case": test.__name__, "status": "FAIL", "checks": checks, "error": str(error), "traceback": traceback.format_exc(), "page_errors": errors, "dialogs": dialogs}
            result["evidence_type"] = "Button DOM fixture on Vite development" if component_fixture else "Production UI with test-owned Wails mock"
            result["production_asset"] = asset
            results.append(result)
            print(json.dumps(result, ensure_ascii=False), flush=True)
            context.close()
        browser.close()
    assert results, "Unknown browser case"
    path = OUTPUT / "browser_results.json"
    combined = results
    if path.exists():
        previous = json.loads(path.read_text())
        if selected or component_fixture:
            names = {r["case"] for r in results}
            combined = [r for r in previous if r["case"] not in names] + results
        else:
            combined += [r for r in previous if r["evidence_type"] == "Button DOM fixture on Vite development"]
    path.write_text(json.dumps(combined, indent=2, ensure_ascii=False) + "\n")
    raise SystemExit(0 if all(r["status"] == "PASS" for r in results) else 1)


if __name__ == "__main__":
    main()
