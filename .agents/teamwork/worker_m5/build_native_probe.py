from pathlib import Path
import json
import os
import subprocess
import tempfile


root = Path(__file__).resolve().parents[3]
module = root / "deskmation"
output = Path("/tmp/deskmation-m5-native-build")
output.mkdir(exist_ok=True)
with tempfile.TemporaryDirectory(prefix="deskmation-m5-native-overlay.") as owned:
    owned = Path(owned)
    main = module / "main.go"
    source = main.read_text()
    assert source.count('"embed"') == 1 and source.count("app.startup(ctx)") == 1
    source = source.replace('"embed"', '"embed"\n\t"os"')
    source = source.replace("app.startup(ctx)", "app.ctx = ctx")
    source = source.replace('UniqueId: "deskmation-automation-single-instance-lock"', 'UniqueId: "deskmation-m5-native-isolated"')
    assert source.count("WebviewIsTransparent: false,") == 1
    source = source.replace("WebviewIsTransparent: false,", 'WebviewIsTransparent: false,\n\t\t\tWebviewUserDataPath: os.Getenv("DESKMATION_M5_WEBVIEW_PROFILE"),')
    main_copy = owned / "main.go"
    main_copy.write_text(source)
    env = os.environ.copy()
    env.update(GOPROXY="off", GOTOOLCHAIN="auto", GOOS="windows", GOARCH="amd64", CGO_ENABLED="0")
    cache = Path(subprocess.check_output(["go", "env", "GOMODCACHE"], cwd=module, env=env, text=True).strip())
    frontend = cache / "github.com/wailsapp/wails/v2@v2.17.0/internal/frontend/desktop/windows/frontend.go"
    source = frontend.read_text()
    assert source.count("chromium := f.chromium") == 1
    source = source.replace("chromium := f.chromium", 'chromium := f.chromium\n\tchromium.AdditionalBrowserArgs = append(chromium.AdditionalBrowserArgs, "--remote-debugging-port=9227", "--remote-debugging-address=127.0.0.1")')
    frontend_copy = owned / "frontend.go"
    frontend_copy.write_text(source)
    overlay = owned / "overlay.json"
    overlay.write_text(json.dumps({"Replace": {str(main): str(main_copy), str(frontend): str(frontend_copy)}}))
    result = subprocess.run(["go", "build", "-p", "1", "-overlay", str(overlay), "-tags", "desktop,production", "-ldflags", "-H=windowsgui", "-o", str(output / "deskmation-m5-native.exe"), "."], cwd=module, env=env)
    raise SystemExit(result.returncode)
