from pathlib import Path
import json
import os
import subprocess
import tempfile

repo = Path(__file__).resolve().parents[2]
source = r'''package main

import (
    "context"
    "encoding/base64"
    "encoding/json"
    "os"
    "path/filepath"

    "deskmation/internal/model"
    "deskmation/internal/nodes/crypto"
    "deskmation/internal/nodes/datetime"
    "deskmation/internal/nodes/spreadsheet"
)

func main() {
    ctx := context.Background()
    root := os.Getenv("REVIEW_TEMP_DIR")
    file := filepath.Join(root, "sample.txt")
    if err := os.WriteFile(file, []byte("hello"), 0600); err != nil { panic(err) }
    input := []model.Item{{JSON: map[string]interface{}{"value": 1}, Binary: map[string]model.BinaryData{"data": {FilePath: file}}}}
    current := &model.Node{Parameters: map[string]interface{}{"action": "base64Encode", "binaryData": true, "binaryProperty": "data", "algorithm": "sha256", "encoding": "hex"}}
    cryptoOutput, err := (&crypto.CryptoNode{}).Execute(ctx, nil, current, input)
    if err != nil { panic(err) }
    current = &model.Node{Parameters: map[string]interface{}{"operation": "writeToFile", "sourceMode": "binary", "binaryProperty": "report", "fileFormat": "csv"}}
    sheetOutput, err := (&spreadsheet.SpreadsheetNode{}).Execute(ctx, nil, current, input)
    if err != nil { panic(err) }
    keys := []string{}
    for key := range sheetOutput[0][0].Binary { keys = append(keys, key) }
    dates := map[string]interface{}{}
    for _, unit := range []string{"days", "hours"} {
        current = &model.Node{Parameters: map[string]interface{}{"action": "roundDate", "date": "2026-11-23T12:45:00+07:00", "timezone": "Asia/Bangkok", "unit": unit, "format": "RFC3339"}}
        out, err := (&datetime.DateTimeNode{}).Execute(ctx, nil, current, nil)
        if err != nil { panic(err) }
        dates[unit] = out[0][0].JSON["date"]
    }
    result := map[string]interface{}{
        "crypto": map[string]interface{}{"actual": cryptoOutput[0][0].JSON["result"], "base64OfInput": base64.StdEncoding.EncodeToString([]byte("hello"))},
        "spreadsheet": map[string]interface{}{"binaryFieldParameter": "report", "outputFields": keys},
        "roundDate": dates,
    }
    if err := json.NewEncoder(os.Stdout).Encode(result); err != nil { panic(err) }
}
'''

with tempfile.TemporaryDirectory(prefix="node-input-review-") as data_dir:
    with tempfile.TemporaryDirectory(prefix="node-input-review-", dir=repo / "deskmation") as code_dir:
        Path(code_dir, "main.go").write_text(source)
        env = dict(os.environ)
        env.update(XDG_CONFIG_HOME=data_dir, REVIEW_TEMP_DIR=data_dir, GOMAXPROCS="2", GOFLAGS="-p=1")
        result = subprocess.run(
            ["go", "run", "./" + Path(code_dir).name],
            cwd=repo / "deskmation", env=env, capture_output=True, text=True, check=True,
        )
        evidence = json.loads(result.stdout)
        assert evidence["crypto"]["actual"] != evidence["crypto"]["base64OfInput"]
        assert evidence["spreadsheet"]["outputFields"] == ["data"]
        assert evidence["roundDate"]["days"] != evidence["roundDate"]["hours"]
        Path(__file__).with_name("runtime-findings.json").write_text(json.dumps(evidence, indent=2) + "\n")
        print(json.dumps(evidence, indent=2))
