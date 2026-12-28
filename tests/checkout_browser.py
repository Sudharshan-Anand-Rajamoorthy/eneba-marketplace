"""Optional local regression test. Build frontend/dist first. Requires Python Playwright and Chromium."""
import os
import secrets
import socket
import sqlite3
import subprocess
import tempfile
import time
from pathlib import Path

from playwright.sync_api import sync_playwright


ROOT = Path(__file__).resolve().parents[1]
DIST = ROOT / "frontend" / "dist"


def verify(browser, base, db):
    context = browser.new_context()
    context.set_default_timeout(10000)
    assets = {"/assets/" + f.name: f for f in (DIST / "assets").iterdir()}

    # Serve only the built SPA inside Chromium. API traffic goes to the temporary Go process.
    def local_only(route):
        url = route.request.url
        if not url.startswith(base + "/"):
            return route.abort()
        path = url[len(base):].split("?")[0]
        if path.startswith("/api/"):
            return route.continue_()
        if path in assets:
            return route.fulfill(path=assets[path])
        if route.request.resource_type == "document":
            return route.fulfill(path=DIST / "index.html")
        route.abort()

    context.route("**/*", local_only)
    page = context.new_page()
    errors = []
    page.on("pageerror", lambda exc: errors.append(str(exc)))

    def click(text):
        page.get_by_text(text, exact=True).first.click()

    def layout(label):
        page.wait_for_timeout(150)
        assert page.evaluate("document.documentElement.scrollWidth <= innerWidth"), label
        if os.getenv("QA_SCREENSHOTS"):
            page.screenshot(path=Path(os.environ["QA_SCREENSHOTS"]) / f"{label}-{page.viewport_size['width']}.png")

    def get(path):
        result = context.request.get(base + "/api/" + path)
        assert result.ok, result.status
        return result.json()

    assert get("products")["total"] == 42
    assert get("products?q=Bloodborne+PS4")["items"][0]["name"] == "Bloodborne"
    assert get("products?q=cyberpunk+207")["total"] == 1
    assert get("products?q=portal+2")["total"] == 1
    assert get("products?category=Role-playing")["total"] == 0
    assert get("products?category=Sandbox")["total"] == 1
    assert get("home")["promotion"]["tagline"]
    assert get("trending-searches")["items"]
    print("API and full catalogue passed")

    for width, height in [(1440, 900), (390, 844)]:
        page.set_viewport_size({"width": width, "height": height})
        page.goto(base)
        page.get_by_text("Best value offers").wait_for()
        layout("home")
        search = page.locator("#global-search")
        search.fill("Bloodborne PS4")
        search.press("Enter")
        page.locator(".product-card h3").get_by_text("Bloodborne", exact=True).wait_for()
        layout("search")
        page.goto(base + "/store")
        page.locator("label").filter(has_text="Sandbox").locator("input").click()
        page.get_by_text("1 result", exact=True).wait_for()
        assert "Minecraft" in page.locator(".product-card h3").inner_text()
        search.fill("Hades 2")
        search.press("Enter")
        page.locator('.product-card[href="/products/1"]').click()
        page.get_by_text("Simulated deal -27%").wait_for()
        page.locator("input[name=offer]").first.click()
        page.get_by_text("Simulated deal -23%").wait_for()
        layout("product")
        print("Layout and filters passed", width)

    page.get_by_label("Add to cart").click()
    click("View cart")
    page.get_by_text("Sold by Pixel Keys").wait_for()
    layout("cart")
    click("Continue to checkout")
    click("Create account")
    email = secrets.token_hex(8) + "@example.com"
    password = secrets.token_hex(16)

    def login():
        page.fill("input[type=email]", email)
        page.fill("input[type=password]", password)
        page.locator("form.auth-panel button.action").click()

    login()
    confirm = "Confirm simulated payment"
    page.get_by_text(confirm).wait_for()
    layout("checkout")
    db.execute("UPDATE offers SET price_cents=2399 WHERE id=2")
    db.commit()
    click(confirm)
    page.get_by_text(confirm).wait_for()
    page.get_by_text("offer price changed", exact=False).wait_for()
    page.locator("main").get_by_text("\u20ac23.99", exact=True).first.wait_for()
    assert page.get_by_role("alert").is_visible()
    print("Price change and refreshed quote passed")

    # Simulate an interrupted request, then edit the cart before retry.
    page.route("**/api/checkout", lambda route: route.abort(), times=1)
    click(confirm)
    page.get_by_text("Retry checkout").wait_for()
    page.get_by_role("alert").wait_for()
    page.reload()
    page.get_by_text("Pending checkout").wait_for()
    for part in ["Hades II", "Pixel Keys", "1 \u00d7", "\u20ac23.99"]:
        assert part in page.locator("main").inner_text()
    layout("pending")
    # Simulate the previous storage format, which held only IDs, quantities and prices.
    page.evaluate("""() => {
        const key = Object.keys(localStorage).find(k => k.startsWith('gamespace-pending-checkout-'))
        const saved = JSON.parse(localStorage.getItem(key))
        saved.items = saved.items.map(({offer_id, quantity, unit_price_cents}) =>
            ({offer_id, quantity, unit_price_cents}))
        localStorage.setItem(key, JSON.stringify(saved))
    }""")
    page.reload()
    page.get_by_text("Retry checkout").wait_for()
    assert "Pixel Keys" in page.locator("main").inner_text()
    assert "Hades II" in page.locator("main").inner_text()
    other = context.new_page()
    other.goto(base + "/products/2")
    other.get_by_label("Add to cart").click()
    page.get_by_text("Your cart changed", exact=False).wait_for()
    assert not page.get_by_text("Retry checkout").count()
    click("Discard pending attempt and review current cart")
    page.get_by_text(confirm).wait_for()
    assert "Stardew Valley" in page.locator("main").inner_text()
    assert db.execute("SELECT COUNT(*) FROM orders").fetchone()[0] == 0
    print("Pending details and changed cart passed")

    # A rejected session must reuse the pending key after login.
    def unauthorized(route):
        headers = route.request.headers
        headers.pop("authorization", None)
        route.continue_(headers=headers)

    page.route("**/api/checkout", unauthorized, times=1)
    with page.expect_response("**/api/checkout") as failed:
        click(confirm)
    assert failed.value.status == 401
    key = failed.value.request.headers["idempotency-key"]
    page.wait_for_url("**/login")
    login()
    page.get_by_text("Retry checkout").wait_for()
    other.goto(base + "/checkout")
    other.get_by_text("Retry checkout").wait_for()

    # Hold a real payment response while a second tab tries to submit.
    waiting = []
    posted = []
    context.on("request", lambda request: posted.append(request) if request.url.endswith("/api/checkout") else None)
    page.route("**/api/checkout", lambda route: waiting.append(route), times=1)
    click("Retry checkout")
    for _ in range(100):
        if waiting:
            break
        page.wait_for_timeout(20)
    assert waiting and waiting[0].request.headers["idempotency-key"] == key
    other.get_by_text("Retry checkout").click()
    other.get_by_text("Another tab is processing", exact=False).wait_for()
    assert len(posted) == 1
    result = waiting[0].fetch()
    assert result.status == 201
    waiting[0].abort()  # The server committed the order, but the reply was lost.
    page.get_by_role("alert").wait_for()
    with page.expect_response("**/api/checkout") as recovered:
        click("Retry checkout")
    assert recovered.value.status == 200 and recovered.value.request.headers["idempotency-key"] == key
    page.locator("code").first.wait_for()
    keys = page.locator("code").all_text_contents()
    assert len(set(keys)) == 2 and all(keys)
    assert db.execute("SELECT total_cents,status FROM orders").fetchall() == [(3298, "paid")]
    assert db.execute("SELECT COUNT(*) FROM digital_keys").fetchone()[0] == 2
    other.get_by_text("Your cart is empty.", exact=False).wait_for()
    click("All orders")
    page.locator('main a[href^="/orders/"]').click()
    page.locator("code").first.wait_for()
    assert page.locator("code").all_text_contents() == keys
    assert not errors, errors
    print("Two tabs, 401, lost response, single payment, key delivery and history passed")
    context.close()


def main():
    with tempfile.TemporaryDirectory() as tmp:
        exe = Path(tmp) / ("qa.exe" if os.name == "nt" else "qa")
        subprocess.run(["go", "build", "-o", str(exe), "."], cwd=ROOT / "backend", check=True)
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", 0))
            port = sock.getsockname()[1]
        dbfile = Path(tmp) / "qa.db"
        env = dict(os.environ, PORT=str(port), DATABASE_PATH=str(dbfile), JWT_SECRET=secrets.token_hex(32),
                   GIN_MODE="release", IGDB_CLIENT_ID="", IGDB_CLIENT_SECRET="", GOOGLE_CLIENT_ID="")

        def start():
            process = subprocess.Popen([str(exe)], cwd=tmp, env=env, stdout=subprocess.DEVNULL)
            try:
                for _ in range(100):
                    if process.poll() is not None:
                        raise RuntimeError(f"Local Go server exited with {process.returncode}")
                    with socket.socket() as sock:
                        sock.settimeout(0.1)
                        if not sock.connect_ex(("127.0.0.1", port)):
                            return process
                    time.sleep(0.05)
                raise TimeoutError("Local Go server did not start")
            except Exception:
                process.terminate()
                process.wait()
                raise

        server = start()
        try:
            assert dbfile.exists()
            with sync_playwright() as pw:
                browser = pw.chromium.launch()
                db = sqlite3.connect(dbfile)
                try:
                    verify(browser, f"http://127.0.0.1:{port}", db)
                    server.terminate()
                    server.wait()

                    def snapshot():
                        tables = ("users", "products", "sellers", "offers", "orders", "order_items", "digital_keys")
                        return [db.execute(f"SELECT * FROM {table} ORDER BY id").fetchall() for table in tables]

                    before = snapshot()
                    # Recreate the pre-upgrade schema on this throwaway test file only.
                    db.execute("DROP TABLE original_genres")
                    db.commit()
                    for _ in range(2):
                        server = start()
                        assert db.execute("SELECT COUNT(*) FROM original_genres").fetchone()[0] == 6
                        assert snapshot() == before
                        server.terminate()
                        server.wait()
                    print("Genre upgrade and restart preserved all seven marketplace tables")
                finally:
                    db.close()
                    browser.close()
        finally:
            server.terminate()
            server.wait()


if __name__ == "__main__":
    main()
