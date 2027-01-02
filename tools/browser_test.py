from playwright.sync_api import sync_playwright
import subprocess, sys, os, tempfile, shutil, base64
from pathlib import Path

# Never open the server in a user's installation.
work = tempfile.TemporaryDirectory()
root = Path(work.name)
os.environ["XDG_CONFIG_HOME"] = str(root / "xdg")
exe = shutil.copy2(sys.argv[1], root / "server")
shots = Path(__file__).resolve().parents[1] / "docs/screenshots"


def shot(name):
    if "--screenshots" in sys.argv:
        page.mouse.move(1, 1)
        page.wait_for_timeout(250)
        page.screenshot(path=str(shots / (name + ".png")))


with sync_playwright() as pw:
    server = subprocess.Popen([exe,"--offline","--no-browser","--data-dir",str(root)], stdout=subprocess.PIPE, text=True)
    try:
        url = server.stdout.readline().strip()
        b = pw.chromium.launch(
            executable_path=os.getenv("CHROME", "/usr/bin/chromium"),
        )
        page = b.new_page(viewport={"width": 1500, "height": 980})
        errors = []
        page.on("pageerror", lambda e: errors.append(str(e)))
        page.on("console", lambda e: print(e.text[:140]) if e.type == "error" else None)
        page.set_default_timeout(7500)
        page.add_init_script("window.chrome ??= {}; window.chrome.webview = {postMessage: m => window.uiReady = m}")
        page.goto(url)
        f = page.locator
        f("#list button").first.wait_for()
        f("#wizard[open]").wait_for()
        page.wait_for_function("() => window.uiReady === 'studio.ui.ready'")
        f("#cancel-setup").click()
        f("#setup").click()
        f("#skip-setup").click()
        page.wait_for_function("()=>D.DB.Setup==='skipped'")
        page.reload()
        f("#list button").first.wait_for()
        assert not f("#wizard").is_visible()
        # Archive persists across launches without changing the order of the library.
        f("#manage-profiles").click()
        f(".managed-row").first.get_by_text("Archivieren", exact=True).click()
        page.wait_for_function("()=>visibleProfiles().length===12 && !pending")
        page.reload()
        f("#manage-profiles").click()
        f(".manager").get_by_text("Archiv · 1", exact=True).click()
        assert f(".managed-row strong").first.text_content() == "Duel"
        f(".managed-row").first.get_by_text("Wiederherstellen", exact=True).click()
        page.wait_for_function("()=>visibleProfiles().length===13 && !pending")
        f("#close").click()
        assert f("#list button").count() == 13
        assert page.evaluate("D.DB.Profiles.every(x=>x.ID.startsWith('atlas-')) && D.Classic.length===7")
        # Save seven personal copies to exercise all optional layouts.
        page.evaluate("""async () => {
          let version=D.DB.Version
          for(const x of D.Classic) await api('save',{P:{...x,ID:'user-'+x.ID},Version:version++})
          await init('user-horizon')
        }""")
        assert f("#stop-driver").is_disabled()
        assert page.evaluate("""() => {
            const saved = D.NativeDisplay
            try {
                D.NativeDisplay = {Running:true, Label:'Duell', Rate:24}
                updateDriverStatus()
                return !document.querySelector('#apply').disabled
            } finally { D.NativeDisplay=saved; updateDriverStatus() }
        }""")
        page.wait_for_timeout(400)
        f("#list button").nth(18).click()
        shot("overview")
        f("#atlas-open").click()
        assert f(".atlas-card").count() == 14
        assert f(".classic-options button").count() == 7
        assert page.evaluate("D.Classic.length===7")
        for i in range(7):
            button = f(".classic-options button").nth(i)
            assert button.locator("span").text_content()
            title = button.locator("strong").text_content()
            button.evaluate("b=>b.click()")
            assert page.evaluate("p.Name") == title + " · Classic"
            for orientation in ("portrait", "landscape"):
                layout = page.evaluate("o=>oriented(p,o).Layout", orientation)
                assert layout.split('text="', 1)[1].split('"', 1)[0] == title.upper()
            assert page.evaluate("p.ID.startsWith('user-') && p.Name.endsWith(' · Classic') && dirty && D.DB.Profiles.length===20")
            assert page.evaluate("oriented(p,'landscape').C.orientation==='landscape'")
            page.evaluate("choose(D.DB.Profiles[18])")
            f("#atlas-open").click()
        f(".atlas-card").first.click()
        assert page.evaluate("p.ID.startsWith('user-') && dirty && D.DB.Profiles.length===20 && !p.ShowSpectrum")
        f("#orientation").select_option("landscape")
        assert page.evaluate("p.C.background_fit==='original' && p.C.background_offset_y==='55'")
        page.evaluate("choose(D.DB.Profiles[1])")
        viewport = page.viewport_size
        page.set_viewport_size({"width":390, "height":844})
        assert page.evaluate("['html','header','main','#work','#tabs','#preview'].every(s=>$(s).scrollWidth<=$(s).clientWidth+2)")
        page.set_viewport_size(viewport)
        assert f("#show-spectrum").count() == 0
        page.evaluate("selectBackground('BG/Atlas/Canopy/portrait.gif'); view()")
        layout = page.evaluate("p.Layout")
        f("#media-only").check()
        assert f("#layers > *").count() == 0
        f("#media-only").uncheck()
        assert page.evaluate("p.Layout") == layout
        page.evaluate("choose(D.DB.Profiles[18], 1)")
        bars = f("#layers [data-kind=spectrum]")
        assert not f("#show-spectrum").is_checked() and bars.count() == 0
        f("#show-spectrum").check()
        assert bars.count() > 0
        f("#orientation").select_option("landscape")
        assert f("#show-spectrum").is_checked() and bars.count() > 0
        f("#show-spectrum").uncheck()
        f("#orientation").select_option("portrait")
        assert bars.count() == 0
        page.evaluate("choose(D.DB.Profiles[18])")
        before = page.evaluate("JSON.stringify(p)")
        f("#ui-language").select_option("en")
        f("html[lang=en]").wait_for()
        assert f("#save").inner_text() == "Save"
        assert page.evaluate("JSON.stringify(p)") == before
        page.reload()
        f("html[lang=en]").wait_for()
        for label in ["Media", "Editor", "Parameters", "Checks", "Sensors"]:
            page.get_by_role("button", name=label, exact=True).click()
        f("#name").fill("Sensoren")
        f("#ui-language").select_option("de")
        f("html[lang=de]").wait_for()
        assert f("#name").input_value() == "Sensoren" and page.evaluate("dirty")
        page.evaluate("choose(D.DB.Profiles[18])")

        def click(t):
            page.get_by_role("button", name=t, exact=True).click()

        page.on(
            "dialog",
            lambda d: d.accept("Testprofil") if d.type == "prompt" else d.accept(),
        )
        assert page.evaluate("()=>D.Media.length===0")
        click("Editor")
        shot("editor")
        assert f("#add-element").is_visible()
        original = page.evaluate("p.Layout")
        f("#add-element").click()
        f(".easy-tiles button").nth(1).click()
        assert page.evaluate("p.Layout !== " + __import__('json').dumps(original))
        page.evaluate("api('validate',{P:p})")
        click("Sperren")
        assert not f(".resize-grip").count()
        click("Entsperren")
        click("Ausblenden")
        assert "# studio-hidden " in page.evaluate("p.Layout")
        click("Einblenden")
        f("#undo-layer").click()
        assert "# studio-hidden " in page.evaluate("p.Layout")
        f("#redo-layer").click()
        assert "# studio-hidden " not in page.evaluate("p.Layout")
        f("#undo-layer").click()
        f("#undo-layer").click()
        f("#undo-layer").click()
        assert page.evaluate("p.Layout")==original
        click("Experte")
        assert page.evaluate("p.Layout")==original
        for i in range(13,20):
            f("#list button").nth(i).click()
            orig = page.evaluate("p.Layout")
            f("#orientation").select_option("landscape")
            assert page.evaluate("p.C.orientation==='landscape' && p.Other.C.orientation==='portrait'")
            assert f("#size").inner_text() == "1920 × 462"
            if i == 18:
                shot("landscape")
            if "--screenshots" in sys.argv:
                f("#screen").screenshot(path=str(root / f"wide-{i}.png"))
                if os.getenv("PREVIEWS"):
                    shutil.copy(root / f"wide-{i}.png",os.environ["PREVIEWS"])
            issues = page.evaluate("""() => {
              const b=document.querySelector('#screen').getBoundingClientRect()
              const boxes=[...document.querySelectorAll('.layer,.tile')].filter(e=>e.textContent).map(e=>({...e.getBoundingClientRect().toJSON(),t:e.textContent}))
              return boxes.filter((a,j)=>a.left<b.left-1 || a.right>b.right+1 || a.top<b.top-1 || a.bottom>b.bottom+1 ||
                boxes.slice(j+1).some(c=>Math.min(a.right,c.right)-Math.max(a.left,c.left)>1 && Math.min(a.bottom,c.bottom)-Math.max(a.top,c.top)>1)).map(a=>a.t)
            }""")
            assert not issues, (i, issues)
            f("#orientation").select_option("portrait")
            assert page.evaluate("p.Layout") == orig
        f("#list button").nth(18).click()
        page.evaluate("()=>{p.Layout=D.Atlas[3].Profile.Layout;p.Other.Layout=D.Atlas[3].Profile.Other.Layout;render()}")
        click("Editor")
        page.route(
            "**/api/live",
            lambda route: route.fulfill(
                json={
                    "V": {"CPU": 54, "GPU": 50, "HOT": 61.1, "DELTA": 61.1 - 50, "PUMP": 1920},
                    "Status": "TEILWEISE",
                    "Max": {},
                    "Issue": "",
                    "Log": "",
                }
            ),
        )
        click("Sensoren")
        for lang, number in [("de", "11,1"), ("en", "11.1")]:
            f("#ui-language").select_option(lang)
            f("html[lang=" + lang + "]").wait_for()
            for orientation, prefix in [("landscape", "DELTA "), ("portrait", "DELTA ")]:
                f("#orientation").select_option(orientation)
                page.wait_for_function(
                    "expected => document.querySelector('#layers').textContent.includes(expected)",
                    arg=prefix + number + " K",
                )
        f("#ui-language").select_option("de")
        f("html[lang=de]").wait_for()
        page.locator("#body select").first.select_option("true")
        page.route(
            "**/api/inspect",
            lambda route: route.fulfill(
                json={"V": {"PUMP":1920},"Max":{},"Status":"TEILWEISE","List":[
                    {
                        "ID": "demo",
                        "Label": "Demo / Board / Pump",
                        "Name": "Pump",
                        "Unit": "RPM",
                        "Value": 1920,
                    }
                ]}
            ),
        )
        page.get_by_text("Sensoren zuordnen · je Profil").click()
        click("Lokale Sensoren laden")
        page.wait_for_function(
            "()=>document.querySelectorAll('#body details select').length===28"
        )
        field = (
            page.locator("#body details select")
            .filter(has=page.locator("option[value=demo]"))
            .nth(3)
        )
        assert "1.920 RPM" in field.locator("option[value=demo]").inner_text()
        field.select_option("demo")
        page.locator("#body details").filter(has=page.locator("#map-PUMP")).first.evaluate(
            "n=>n.scrollIntoView({block:'center'})"
        )
        shot("sensors")
        assert page.evaluate("()=>p.Bindings.PUMP==='demo'")
        click("Als globalen Standard speichern")
        page.wait_for_function("()=>!pending && D.DB.Defaults?.[p.C.lhm_url]?.Bindings.PUMP==='demo'")
        assert page.evaluate("()=>!p.Bindings.PUMP")
        activation = page.locator("#body select").first
        assert activation.input_value() == "global"
        activation.select_option("false")
        assert page.evaluate("()=>p.LocalActivation && p.C.lhm==='false'")
        page.get_by_text("Sensoren zuordnen · je Profil").click()
        click("Lokale Sensoren laden")
        pump = f("#map-PUMP")
        pump.wait_for()
        assert "Global" in pump.locator("option:checked").inner_text()
        pump.select_option("off")
        assert page.evaluate("()=>p.Bindings.PUMP==='off'")
        click("Profil auf Standard zurücksetzen")
        assert activation.input_value() == "global"
        assert page.evaluate("()=>!p.Bindings.PUMP && D.DB.Defaults[p.C.lhm_url].Bindings.PUMP==='demo'")
        page.locator("#work").evaluate("n=>n.scrollTop=0")
        click("Parameter")
        page.get_by_placeholder("Parameter oder Beschreibung suchen …").fill("background")
        shot("parameters")
        click("Prüfung")
        click("Alle prüfen")
        page.wait_for_function(
            "()=>document.querySelector('pre').textContent.split('OK').length===41"
        )
        shot("checks")
        for i in range(13,20):
            f("#list button").nth(i).click()
            click("Editor")
            assert f("#layers").inner_text() or f(".layer").count()
        f("#list button").nth(17).click()
        click("Editor")
        assert page.evaluate("p.C.layout==='custom' && p.Layout.includes('THERMAL')")
        f("#list button").nth(18).click()
        click("Editor")
        click("Als Ebenen laden")
        assert f(".layer").count() > 4
        click("＋ Neu")
        click("＋ Ebene")
        assert f(".layer").count() == 3
        page.mouse.move(
            *page.evaluate(
                "()=>{let b=document.querySelector('.selected').getBoundingClientRect();return [b.x+b.width/2,b.y+b.height/2]}"
            )
        )
        page.mouse.down()
        page.mouse.move(900, 480, steps=4)
        page.mouse.up()
        # One transparent pixel, generated in the disposable test directory only.
        gif = base64.b64decode("R0lGODlhAQABAIAAAAAAAP///ywAAAAAAQABAAACAUwAOw==")
        (root / "BG/Mood/unit.gif").write_bytes(gif)
        (root / "test.gif").write_bytes(gif)
        click("Medien")
        click("Aktualisieren")
        page.wait_for_function("()=>D.Media.includes('BG/Mood/unit.gif')")
        f("input[type=file]").set_input_files(str(root / "test.gif"))
        page.wait_for_function("()=>p.C.background?.startsWith('BG/Studio/')")
        click("Zufälliges Mood-GIF")
        assert page.evaluate("()=>p.C.background.startsWith('BG/Mood/')")
        click("Parameter")
        page.get_by_placeholder("Parameter oder Beschreibung suchen …").fill("lhm")
        page.route(
            "**/api/live",
            lambda route: route.fulfill(
                json={
                    "V": {"CPU": 54, "GPU": 46, "PUMP": 1920},
                    "Status": "TEILWEISE",
                    "Max": {},
                    "Issue": "",
                    "Log": "",
                }
            ),
        )
        click("Sensoren")
        page.locator("#body select").first.select_option("true")
        page.wait_for_timeout(250)
        click("Prüfung")
        click("Entwurf prüfen")
        page.wait_for_timeout(200)
        print(f("pre").inner_text(), errors)
        portrait = page.evaluate("p.Layout")
        f("#orientation").select_option("landscape")
        page.evaluate("()=>{p.Layout+='\\n# wide edit'; mark()}")
        click("Speichern")
        page.wait_for_function("()=>!pending")
        print(f("#toast").inner_text())
        assert f("#list button").count() == 21
        assert page.evaluate("p.Layout.endsWith('# wide edit') && p.C.orientation==='landscape'")
        f("#orientation").select_option("portrait")
        assert page.evaluate("p.Layout") == portrait
        f("#orientation").select_option("landscape")
        click("Offline übernehmen")
        page.wait_for_function("()=>!pending")
        assert "Testprofil" in f("#active").inner_text()
        f("#list button").nth(18).click()
        click("Offline übernehmen")
        page.wait_for_function("()=>!pending")
        click("Prüfung")
        click("Alle prüfen")
        page.wait_for_timeout(400)
        page.wait_for_function("()=>document.querySelector('pre').textContent.split('OK').length===43")
        print(f("pre").inner_text())
        assert f("pre").inner_text().count("OK") == 42
        f("#list button").last.click()
        click("Löschen")
        page.wait_for_function("()=>!pending")
        assert f("#list button").count() == 20
        # Stop leaves the editor and its unsaved draft intact.
        page.route("**/api/stopDriver", lambda route: route.fulfill(json={"Driver":False,"ForceRequired":False}))
        page.evaluate("()=>{D.Driver=true;updateDriverStatus()}")
        f("#name").fill("Unsaved")
        f("#stop-driver").click()
        page.wait_for_function("()=>!pending && !D.Driver")
        assert f("#name").input_value()=="Unsaved" and page.evaluate("dirty")
        page.evaluate("choose(D.DB.Profiles[0])")
        # Wizard saves a separate profile without changing the active one.
        previous = page.evaluate("JSON.stringify(D.DB.Active)")
        f("#setup").click()
        f("#wizard select").first.select_option("en")
        f("#next-setup").click()
        f("#wizard select").first.select_option("landscape")
        f("#next-setup").click()
        page.unroute("**/api/inspect")
        page.route("**/api/inspect", lambda route: route.fulfill(json={"List":[
            {"ID":"fan6","Unit":"RPM","Label":"Board / Fan #6","Name":"Fan #6","Value":3300}
        ]}))
        f("#scan-setup").click()
        f("#setup-PUMP").select_option("fan6")
        page.wait_for_function("()=>document.querySelector('#setup-PUMP')?.value==='fan6' && !document.querySelector('#next-setup').disabled")
        f("#wizard select").first.select_option("")
        f("#next-setup").click()
        f("#wizard input").fill("Starter 15")
        for _ in range(3):
            f("#next-setup").click()
        page.wait_for_function("()=>D.DB.Setup==='completed'")
        assert page.evaluate("JSON.stringify(D.DB.Active)") == previous
        assert page.evaluate("p.Name==='Starter 15' && p.C.orientation==='landscape' && p.C.lhm==='false'")
        page.reload()
        f("html[lang=en]").wait_for()
        assert not f("#wizard").is_visible()
        assert not errors, errors
        click("System")
        f("#health-results .health-line").first.wait_for()
        f("#startup-state .health-line").first.wait_for()
        f("#backup-now").click()
        page.wait_for_function("()=>!pending && document.querySelector('.recovery-entry')?.innerText.includes('Manual')")
        version = page.evaluate("D.DB.Version")
        f(".recovery-entry button").first.click()
        page.wait_for_function("()=>!pending && document.querySelector('.recovery-entry')?.innerText.includes('Before restore')")
        assert page.evaluate("D.DB.Version") == version + 1
        assert not errors, errors
        print("Browser PASS")
        b.close()
    finally:
        server.terminate()
        server.wait(timeout=10)
        work.cleanup()
