from playwright.sync_api import sync_playwright
import subprocess, sys, os, tempfile, shutil, base64
from pathlib import Path

# Never open the server in a user's installation.
work = tempfile.TemporaryDirectory()
root = Path(work.name)
exe = shutil.copy2(sys.argv[1], root / "server")
shots = Path(__file__).resolve().parents[1] / "docs/screenshots"


def shot(name):
    if "--screenshots" in sys.argv:
        page.mouse.move(1, 1)
        page.wait_for_timeout(250)
        page.screenshot(path=str(shots / (name + ".png")))


with sync_playwright() as pw:
    server = subprocess.Popen([exe], stdout=subprocess.PIPE, text=True)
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
        page.goto(url)
        f = page.locator
        f("#list button").first.wait_for()
        page.wait_for_timeout(400)
        f("#list button").nth(8).click()
        shot("overview")

        def click(t):
            page.get_by_role("button", name=t, exact=True).click()

        page.on(
            "dialog",
            lambda d: d.accept("Testprofil") if d.type == "prompt" else d.accept(),
        )
        assert page.evaluate("()=>D.Media.length===0")
        click("Editor")
        shot("editor")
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
        page.route(
            "**/api/scan",
            lambda route: route.fulfill(
                json=[
                    {
                        "ID": "demo",
                        "Label": "Demo / Board / Pump",
                        "Name": "Pump",
                        "Unit": "RPM",
                        "Value": 1920,
                    }
                ]
            ),
        )
        page.get_by_text("Sensoren zuordnen · je Profil").click()
        click("Lokale Sensoren laden")
        page.wait_for_function(
            "()=>document.querySelectorAll('#body details select').length===20"
        )
        field = (
            page.locator("#body details select")
            .filter(has=page.locator("option[value=demo]"))
            .nth(3)
        )
        field.select_option("demo")
        page.locator("#body details").first.evaluate(
            "n=>n.scrollIntoView({block:'center'})"
        )
        shot("sensors")
        assert page.evaluate("()=>p.Bindings.PUMP==='demo'")
        page.locator("#work").evaluate("n=>n.scrollTop=0")
        click("Parameter")
        page.get_by_placeholder("Parameter oder Beschreibung suchen …").fill("spectrum")
        shot("parameters")
        click("Prüfung")
        click("Alle prüfen")
        page.wait_for_function(
            "()=>document.querySelector('pre').textContent.split('OK').length===11"
        )
        shot("checks")
        for i in range(10):
            f("#list button").nth(i).click()
            click("Editor")
            assert f("#layers").inner_text() or f(".layer").count()
        f("#list button").nth(7).click()
        click("Editor")
        assert f("#body select").count() >= 18
        f("#list button").nth(8).click()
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
        click("Speichern")
        page.wait_for_timeout(250)
        print(f("#toast").inner_text())
        assert f("#list button").count() == 11
        click("Auf LCD anwenden ↗")
        page.wait_for_timeout(300)
        assert "Testprofil" in f("#active").inner_text()
        f("#list button").nth(8).click()
        click("Auf LCD anwenden ↗")
        page.wait_for_timeout(300)
        click("Prüfung")
        click("Alle prüfen")
        page.wait_for_timeout(400)
        print(f("pre").inner_text())
        assert f("pre").inner_text().count("OK") == 11
        f("#list button").last.click()
        click("Löschen")
        page.wait_for_timeout(200)
        assert f("#list button").count() == 10
        assert not errors, errors
        print("Browser PASS")
        b.close()
    finally:
        server.terminate()
        server.wait()
        work.cleanup()
