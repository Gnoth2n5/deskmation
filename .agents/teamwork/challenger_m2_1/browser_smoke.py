"""Run Phase 2 browser checks against a test-owned Wails mock."""

import json
import os
from pathlib import Path

from playwright.sync_api import sync_playwright


OUTPUT = Path(__file__).parent
URL = os.environ.get("DESKMATION_TEST_URL", "http://127.0.0.1:5192")
CHROME = "/home/v25050017/.cache/ms-playwright/chromium-1232/chrome-linux64/chrome"


def node(identifier, x, y, trigger=False):
    return {
        "id": identifier,
        "name": identifier,
        "type": "deskmation.manualTrigger" if trigger else "deskmation.httpRequest",
        "typeVersion": 1,
        "position": {"x": x, "y": y},
        "parameters": {},
    }


def workflow(identifier, nodes, connections=None):
    return {
        "id": identifier,
        "name": identifier,
        "active": False,
        "nodes": nodes,
        "connections": connections or {},
    }


WORKFLOWS = [
    workflow("single", [node("single-node", 200, 200, True)]),
    workflow("other", [node("other-node", 100, 100, True)]),
    workflow("large", [node(f"large-{i}", i * 300, 200, i == 0) for i in range(50)]),
    workflow("interaction", [node("a", 100, 200, True), node("b", 450, 200), node("c", 800, 200)], {
        "a": {"main": [[{"node": "b", "type": "main", "index": 0}]]},
        "b": {"main": [[{"node": "c", "type": "main", "index": 0}]]},
    }),
    workflow("edge", [node("edge-a", 100, 200, True), node("edge-b", 450, 200)], {
        "edge-a": {"main": [[{"node": "edge-b", "type": "main", "index": 0}]]},
    }),
]
DESCRIPTORS = [
    {"type": "deskmation.manualTrigger", "name": "Manual Trigger", "category": "trigger", "description": "Start", "icon": "Play", "outputs": ["main"]},
    {"type": "deskmation.httpRequest", "name": "HTTP Request", "category": "action", "description": "Request", "icon": "Globe", "outputs": ["main"]},
]


def viewport(page):
    return page.locator(".react-flow__viewport").evaluate("el => { const m = new DOMMatrixReadOnly(getComputedStyle(el).transform); return {x:m.e,y:m.f,zoom:m.a}; }")


def stored(page, identifier):
    return page.evaluate("id => JSON.parse(localStorage.getItem('deskmation_viewport_' + id))", identifier)


def close_to(actual, expected):
    assert actual is not None, (actual, expected)
    for key in ("x", "y", "zoom"):
        assert abs(actual[key] - expected[key]) < 0.001, (actual, expected)


def open_workflow(page, identifier):
    page.get_by_text(identifier, exact=True).click()
    page.locator(".react-flow").wait_for()
    page.wait_for_timeout(500)


def back(page):
    page.get_by_title("Back to Workflows Dashboard").click()
    page.locator(".react-flow").wait_for(state="detached")


def center(locator):
    box = locator.bounding_box()
    assert box, "Expected a visible element"
    return box["x"] + box["width"] / 2, box["y"] + box["height"] / 2


def drag(page, start, finish):
    page.mouse.move(*start)
    page.mouse.down()
    page.mouse.move(*finish, steps=12)
    page.mouse.up()
    page.wait_for_timeout(250)


def main():
    checks = []
    errors = []
    with sync_playwright() as playwright:
        browser = playwright.chromium.launch(executable_path=CHROME, headless=True, args=["--no-sandbox"])
        context = browser.new_context(viewport={"width": 1440, "height": 900})
        context.add_init_script("""
            window.testWorkflows = %s;
            window.go = {main: {App: {
                GetAvailableNodes: async () => %s,
                ListWorkflows: async () => structuredClone(window.testWorkflows),
                SaveWorkflow: async wf => { const i = window.testWorkflows.findIndex(w => w.id === wf.id); if (i < 0) window.testWorkflows.push(structuredClone(wf)); else window.testWorkflows[i] = structuredClone(wf); },
                DeleteWorkflow: async id => { window.testWorkflows = window.testWorkflows.filter(w => w.id !== id); }
            }}};
        """ % (json.dumps(WORKFLOWS), json.dumps(DESCRIPTORS)))
        page = context.new_page()
        page.on("pageerror", lambda error: errors.append(str(error)))
        page.goto(URL)

        open_workflow(page, "single")
        initial = viewport(page)
        assert 0.2 <= initial["zoom"] <= 0.9, initial
        assert abs(initial["zoom"] - 0.9) < 0.001, initial
        page.screenshot(path=str(OUTPUT / "single-fit.png"))
        checks.append("Single-node first fit clamps zoom to 0.9")
        back(page)
        close_to(stored(page, "single"), initial)
        open_workflow(page, "single")
        close_to(viewport(page), initial)
        checks.append("First fit is captured on editor exit without a user move")
        pane = page.locator(".react-flow__pane").bounding_box()
        drag(page, (pane["x"] + 30, pane["y"] + 40), (pane["x"] + 130, pane["y"] + 120))
        moved = viewport(page)
        assert moved != initial
        close_to(stored(page, "single"), moved)
        back(page)
        open_workflow(page, "single")
        close_to(viewport(page), moved)
        checks.append("Pan is saved and restored on editor reopen")

        page.locator(".react-flow__controls-fitview").click()
        page.wait_for_timeout(500)
        fitted = viewport(page)
        close_to(stored(page, "single"), fitted)
        back(page)
        open_workflow(page, "single")
        close_to(viewport(page), fitted)
        checks.append("Controls Fit View is saved and restored")
        pane = page.locator(".react-flow__pane").bounding_box()
        page.mouse.move(pane["x"] + 30, pane["y"] + 40)
        page.mouse.down()
        page.mouse.move(pane["x"] + 160, pane["y"] + 120, steps=8)
        interrupted = viewport(page)
        page.get_by_title("Back to Workflows Dashboard").evaluate("el => el.click()")
        page.locator(".react-flow").wait_for(state="detached")
        page.mouse.up()
        close_to(stored(page, "single"), interrupted)
        open_workflow(page, "single")
        close_to(viewport(page), interrupted)
        checks.append("Editor exit during an active pan captures the latest transform")
        back(page)

        expected_other = {"x": 170, "y": 130, "zoom": 0.6}
        page.evaluate("v => localStorage.setItem('deskmation_viewport_other', JSON.stringify(v))", expected_other)
        open_workflow(page, "other")
        close_to(viewport(page), expected_other)
        back(page)
        open_workflow(page, "single")
        close_to(viewport(page), interrupted)
        checks.append("Two workflow viewports remain independent")
        back(page)
        page.evaluate("() => localStorage.setItem('deskmation_viewport_other', '{invalid')")
        open_workflow(page, "other")
        assert abs(viewport(page)["zoom"] - 0.9) < 0.001
        checks.append("Malformed saved viewport falls back to first fit")
        back(page)
        open_workflow(page, "large")
        assert abs(viewport(page)["zoom"] - 0.2) < 0.001
        page.screenshot(path=str(OUTPUT / "large-fit.png"))
        checks.append("Fifty-node first fit clamps zoom to 0.2")
        back(page)

        open_workflow(page, "interaction")
        page.locator('.react-flow__node[data-id="b"]').click()
        page.keyboard.press("Delete")
        page.wait_for_timeout(150)
        assert page.locator(".react-flow__node").count() == 2
        assert page.locator(".react-flow__edge").count() == 0
        checks.append("Delete removes a node and both incident edges")
        page.locator('.react-flow__node[data-id="c"]').click()
        page.keyboard.press("Backspace")
        page.wait_for_timeout(150)
        assert page.locator(".react-flow__node").count() == 1
        page.locator('.react-flow__node[data-id="a"]').click()
        page.locator('header input[type="text"]').click()
        page.keyboard.press("End")
        page.keyboard.press("Delete")
        page.keyboard.press("Backspace")
        assert page.locator(".react-flow__node").count() == 1
        checks.append("Backspace removes a node; text editing preserves selected nodes")
        back(page)

        open_workflow(page, "edge")
        edge_point = page.locator(".react-flow__edge-path").evaluate("el => { const p = el.getPointAtLength(el.getTotalLength()/2).matrixTransform(el.getScreenCTM()); return {x:p.x,y:p.y}; }")
        page.mouse.click(edge_point["x"], edge_point["y"])
        page.keyboard.press("Delete")
        page.wait_for_timeout(150)
        assert page.locator(".react-flow__edge").count() == 0
        assert page.locator(".react-flow__node").count() == 2
        checks.append("Delete removes a selected edge and keeps both nodes")

        start = center(page.locator('.react-flow__node[data-id="edge-a"]'))
        drag(page, start, (start[0] + 50, start[1] + 35))
        after = center(page.locator('.react-flow__node[data-id="edge-a"]'))
        assert after[0] - start[0] > 45
        assert after[1] - start[1] > 30
        checks.append("Node dragging still updates its position")
        source = center(page.locator('.react-flow__node[data-id="edge-a"] .react-flow__handle.source'))
        target = center(page.locator('.react-flow__node[data-id="edge-b"] .react-flow__handle.target'))
        drag(page, source, target)
        assert page.locator(".react-flow__edge").count() == 1
        checks.append("Handle-to-handle connection still creates an edge")
        edge_point = page.locator(".react-flow__edge-path").evaluate("el => { const p = el.getPointAtLength(el.getTotalLength()/2).matrixTransform(el.getScreenCTM()); return {x:p.x,y:p.y}; }")
        page.mouse.click(edge_point["x"], edge_point["y"])
        page.keyboard.press("Backspace")
        page.wait_for_timeout(150)
        assert page.locator(".react-flow__edge").count() == 0
        assert page.locator(".react-flow__node").count() == 2
        checks.append("Backspace also removes a selected edge")
        back(page)

        restored = {"x": 210, "y": 160, "zoom": 0.6}
        page.evaluate("v => localStorage.setItem('deskmation_viewport_edge', JSON.stringify(v))", restored)
        open_workflow(page, "edge")
        close_to(viewport(page), restored)
        pane = page.locator(".react-flow__pane").bounding_box()
        drop_x, drop_y = pane["x"] + 650, pane["y"] + 420
        expected = {"x": (drop_x - pane["x"] - restored["x"]) / restored["zoom"], "y": (drop_y - pane["y"] - restored["y"]) / restored["zoom"]}
        card = page.locator('[draggable="true"]').filter(has=page.get_by_text("HTTP Request", exact=True))
        data_transfer = page.evaluate_handle("new DataTransfer()")
        card.dispatch_event("dragstart", {"dataTransfer": data_transfer})
        page.locator(".react-flow__pane").dispatch_event("drop", {"dataTransfer": data_transfer, "clientX": drop_x, "clientY": drop_y})
        page.wait_for_timeout(200)
        assert page.locator(".react-flow__node").count() == 3
        added = page.locator('.react-flow__node:not([data-id="edge-a"]):not([data-id="edge-b"])')
        position = added.evaluate("el => { const m = new DOMMatrixReadOnly(getComputedStyle(el).transform); return {x:m.e,y:m.f}; }")
        assert abs(position["x"] - expected["x"]) < 0.001, (position, expected)
        assert abs(position["y"] - expected["y"]) < 0.001, (position, expected)
        checks.append("Catalog drag-drop uses the restored viewport transform")

        source = center(page.locator('.react-flow__node[data-id="edge-a"] .react-flow__handle.source'))
        drag(page, source, (pane["x"] + 750, pane["y"] + 600))
        page.locator('[aria-label="Right Dock (Node Catalog)"]').wait_for()
        card.click()
        page.wait_for_timeout(200)
        assert page.locator(".react-flow__node").count() == 4
        assert page.locator(".react-flow__edge").count() == 1
        checks.append("Connect-to-create still adds and connects a node")
        back(page)
        open_workflow(page, "edge")
        assert page.locator(".react-flow__node").count() == 4
        assert page.locator(".react-flow__edge").count() == 1
        checks.append("Connect-to-create edge survives save and reopen")
        back(page)
        page.on("dialog", lambda dialog: dialog.accept())
        row = page.locator("div.group").filter(has=page.get_by_text("edge", exact=True))
        row.get_by_title("Delete workflow").click()
        page.wait_for_timeout(150)
        assert stored(page, "edge") is None
        checks.append("Successful workflow deletion clears its stored viewport")
        assert not errors, errors
        result = {"checks": checks, "page_errors": errors, "initial_viewport": initial, "fitted_viewport": fitted}
        (OUTPUT / "browser_results.json").write_text(json.dumps(result, indent=2) + "\n")
        print(json.dumps(result, indent=2))
        context.close()
        browser.close()


if __name__ == "__main__":
    main()
