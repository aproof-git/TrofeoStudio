import re, json, sys
from pathlib import Path

src = Path(sys.argv[1]) / "src"
s = (src / "schema.rs").read_text(encoding="utf-8")
q = r'"((?:[^"\\]|\\.)*)"'


def strings(s):
    return re.findall(q, s)


def block(s, n):
    return re.search(r"const " + n + r": [^=]+=\s*&\[(.*?)\];", s, re.S)[1]


def first(s, n):
    return re.findall(r'\("([^"]+)"', block(s, n))


out = {}
for m in re.finditer(
    r'Field::new\("(\w+)", "(\w+)", ' + q + r", " + q + r", (.*?)\)\);", s, re.S
):
    k, g, en, it, body = m.groups()
    typ = re.match(r"\w+", body)[0]
    choices = []
    if typ in ["Choice", "Multi"]:
        a = body.split("(", 1)[1].split(")", 1)[0]
        choices = strings(a if a.startswith("&") else block(s, a))
    if typ == "Bool":
        choices = ["true", "false"]
    a = re.search(r'\.def\("([^"]*)"', body)
    b = re.search(r"\.help\(\s*" + q, body)
    nums = (
        re.findall(r"-?\d+\.?\d*", body.split(")")[0])
        if typ in ("int", "Float")
        else []
    )
    out[k] = dict(
        g=g,
        t=typ,
        c=choices,
        d=a[1] if a else "",
        h=b[1].replace('\\"', '"') if b else en,
        r=".restart()" in body,
        n=nums,
    )
for k in first(s, "ITEMS"):
    for suffix, t in zip(
        ["size", "position", "color", "backdrop"], ["int", "Choice", "Color", "Bool"]
    ):
        out[k + "_" + suffix] = dict(
            g="items",
            t=t,
            c=(
                {
                    "Choice": strings(block(s, "POSITIONS")),
                    "Bool": ["true", "false"],
                }.get(t, [])
            ),
            n=[1, 30] if t == "int" else [],
        )
for k in first(s, "TILE_KINDS"):
    out["tile_" + k + "_color"] = dict(g="tiles", t="BarColor")
for k in ["cpu_temp", "gpu_temp", "cpu_load", "gpu_load", "ram"]:
    out["alert_" + k] = dict(g="screen", t="int", n=[0, 150 if "temp" in k else 100])
for k in ["margin", "margin_top", "margin_left", "margin_right", "margin_bottom"]:
    out[k] = dict(g="screen", t="int", n=[0, 150 if k == "margin" else 220])
f = (src / "free.rs").read_text(encoding="utf-8")
print(
    len(out),
    "missing literals",
    set(re.findall('Field::new\\("(\\w+)"', s)) - set(out),
    [k for k, v in out.items() if v["t"] == "Choice" and not v["c"]],
)
print(
    [
        (k, v["n"])
        for k, v in out.items()
        if v["t"] in ["int", "Float"] and len(v["n"]) != 2
    ]
)
Path("web/schema.json").write_text(
    json.dumps(
        dict(
            fields=out,
            layouts=first(s, "LAYOUT_NAMES"),
            placeholders=strings(block(f, "PLACEHOLDERS")),
            metrics=first(f, "METRICS"),
            tiles=first(s, "TILE_KINDS"),
        ),
        ensure_ascii=False,
    )
)
part = f[f.index("fn parse_line") :].split("other =>")[0]
props = {k: [] for k in re.findall(r'^            "(\w+)" =>', part, re.M)}
ranges = {
    k: [float(a), float(b)]
    for k, a, b in re.findall(
        r'"(\w+)" => .*?number\(&k, v, ([\d.-]+), ([\d.-]+)\)', part
    )
}
for k, n in [
    ("object", "CozyObject"),
    ("channel", "SpecChannel"),
    ("band", "SpecBand"),
    ("style", "SpecStyle"),
    ("shape", "SpecShape"),
]:
    props[k] = strings(re.search(n + r" \{ ([^}]+)", f)[1])
for k in "sym flip anim react light".split():
    props[k] = ["true", "false"]
props.update(
    font=["smooth", "pixel"],
    weight=["light", "regular", "medium"],
    anchor="tl t tr l c r bl b br".split(),
    value=first(f, "METRICS"),
    sort=["cpu", "ram"],
)
path = Path("web/schema.json")
path.write_text(
    json.dumps(
        dict(
            **json.loads(path.read_text(encoding="utf-8")), props=props, ranges=ranges
        ),
        ensure_ascii=False,
    )
)

# Ship only the upstream layout text. Do not copy a user's runtime layouts.
builtin = {
    f.stem: f.read_text(encoding="utf-8")
    for f in sorted((src / "free_builtin").glob("*.layout"))
}
assert len(builtin) == 94
Path("templates/builtin.json").write_text(
    json.dumps(builtin, ensure_ascii=False, indent=2) + "\n", encoding="utf-8"
)
