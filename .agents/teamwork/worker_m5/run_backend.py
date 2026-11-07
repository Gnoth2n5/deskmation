from pathlib import Path
import os
import shutil
import subprocess
import tempfile


root = Path(__file__).resolve().parents[3]
module = root / "deskmation"
with tempfile.TemporaryDirectory(prefix="m5_owned_", dir=module) as source:
    source = Path(source)
    shutil.copyfile(module / "app.go", source / "app.go")
    shutil.copyfile(Path(__file__).with_name("backend_app_test.go"), source / "app_test.go")
    with tempfile.TemporaryDirectory(prefix="deskmation-m5-app-env.") as owned:
        env = os.environ.copy()
        for key, child in [("XDG_CONFIG_HOME", "config"), ("APPDATA", "config"), ("TMPDIR", "tmp"), ("N8N_USER_FOLDER", "user")]:
            path = Path(owned) / child
            path.mkdir(exist_ok=True)
            env[key] = str(path)
        env.update(GOPROXY="off", GOTOOLCHAIN="auto")
        result = subprocess.run(["go", "test", "-p", "1", "-count=1", "-v", "."], cwd=source, env=env)
        raise SystemExit(result.returncode)
