#!/usr/bin/env python3
import pathlib
import shutil
import sys
import os


BRAND = "bigTools"
SITE_URL = os.environ.get("SITE_URL", "https://shop.example.com")


def replace_text(path, replacements):
    text = path.read_text(encoding="utf-8")
    for old, new in replacements:
        text = text.replace(old, new)
    path.write_text(text, encoding="utf-8")


def replace_visible_branding(root):
    extensions = {".html", ".ts", ".vue"}
    protected_markers = (
        "DujiaoPay",
        "dujiaopay",
        "protocol:",
        "section1Body:",
        "section2Body:",
        "section3Body:",
    )
    for path in root.rglob("*"):
        if not path.is_file() or path.suffix not in extensions:
            continue
        lines = path.read_text(encoding="utf-8").splitlines(keepends=True)
        changed = False
        output = []
        for line in lines:
            if not any(marker in line for marker in protected_markers):
                updated = line.replace("Dujiao-Next Admin", "bigTools Admin")
                updated = updated.replace("Dujiao-Next", BRAND)
                updated = updated.replace("D&J", "BT")
                if updated != line:
                    changed = True
                line = updated
            output.append(line)
        if changed:
            path.write_text("".join(output), encoding="utf-8")


def brand_admin(root, logo):
    shutil.copy2(logo, root / "public" / "bigtools-logo.png")
    (root / "public" / "dj.svg").unlink(missing_ok=True)
    replace_visible_branding(root)
    replace_text(
        root / "src" / "views" / "Dashboard.vue",
        [
            ("import DashboardAd from '@/components/admin/DashboardAd.vue'\n", ""),
            ('      <DashboardAd slot-code="dashboard_top_banner" layout="banner" />\n', ""),
            ('        <DashboardAd slot-code="dashboard_kpi_card" layout="card" />\n', ""),
            ('      <DashboardAd slot-code="dashboard_sponsored" layout="compact" />\n', ""),
        ],
    )
    (root / "src" / "components" / "admin" / "DashboardAd.vue").unlink(missing_ok=True)
    replace_text(
        root / "index.html",
        [
            ('href="/dj.svg"', 'href="/bigtools-logo.png"'),
            ("<title>bigTools Admin</title>", "<title>bigTools Admin</title>"),
        ],
    )
    replace_text(
        root / "src" / "layouts" / "AdminLayout.vue",
        [
            (
                '<div class="py-6" :class="sidebarCollapsed ? \'px-2\' : \'px-6\'">',
                '<div class="py-6" :class="sidebarCollapsed ? \'px-2\' : \'px-6\'">\n'
                '          <img src="/bigtools-logo.png" alt="bigTools" '
                ':class="sidebarCollapsed ? \'mx-auto h-9 w-9 rounded-lg object-cover\' : '
                '\'mb-3 h-14 w-14 rounded-xl object-cover shadow-sm\'" />',
            ),
            ("https://github.com/dujiao-next", SITE_URL),
        ],
    )
    replace_text(
        root / "src" / "views" / "Login.vue",
        [
            ("https://github.com/dujiao-next", SITE_URL),
            (
                "<CardHeader>",
                '<CardHeader>\n'
                '            <img src="/bigtools-logo.png" alt="bigTools" '
                'class="mx-auto mb-3 h-20 w-20 rounded-2xl object-cover shadow-sm" />',
            ),
        ],
    )


def brand_user(root, logo):
    shutil.copy2(logo, root / "public" / "bigtools-logo.png")
    (root / "public" / "dj.svg").unlink(missing_ok=True)
    replace_visible_branding(root)
    replace_text(
        root / "index.html",
        [
            (
                '<meta name="viewport" content="width=device-width, initial-scale=1.0" />',
                '<meta name="viewport" content="width=device-width, initial-scale=1.0" />\n'
                '  <link id="site-favicon" rel="icon" href="/bigtools-logo.png" />',
            ),
        ],
    )
    replace_text(
        root / "src" / "components" / "Navbar.vue",
        [
            (
                '<span class="theme-wordmark-text">{{ brandSiteName }}</span>',
                '<img src="/bigtools-logo.png" alt="bigTools" '
                'class="h-9 w-9 rounded-lg object-cover shadow-sm" />\n'
                '        <span class="theme-wordmark-text">{{ brandSiteName }}</span>',
            ),
        ],
    )
    replace_text(
        root / "src" / "components" / "Footer.vue",
        [
            ("https://github.com/dujiao-next", SITE_URL),
            ('aria-label="bigTools on GitHub"', 'aria-label="bigTools"'),
        ],
    )


def brand_api(root):
    replace_text(
        root / "cmd" / "server" / "main.go",
        [
            ("Dujiao-Next API", "bigTools API"),
            ("Dujiao-Next", "bigTools"),
        ],
    )
    replace_text(
        root / "internal" / "adgateway" / "url_release.go",
        [
            (
                'const ServerURL = "https://ads-gateway.dujiao-next.com"',
                'const ServerURL = "http://127.0.0.1:9"',
            ),
        ],
    )
    replace_text(
        root / "internal" / "router" / "router.go",
        [
            ('\t\t\t\tauthorized.GET("/ads/render/:slotCode", adminHandler.GetAdRender)\n', ""),
            ('\t\t\t\tauthorized.POST("/ads/impression", adminHandler.PostAdImpression)\n', ""),
        ],
    )
    replace_text(
        root / "internal" / "authz" / "bootstrap.go",
        [
            (
                '\t\t\t\t{Object: "/admin/ads/impression", Action: "POST"},'
                "                // 广告曝光埋点，所有管理员可触发\n",
                "",
            ),
        ],
    )


def main():
    if len(sys.argv) != 4:
        raise SystemExit("usage: brand_sources.py <admin|user|api> <source-root> <logo>")
    target, root_arg, logo_arg = sys.argv[1:]
    root = pathlib.Path(root_arg)
    logo = pathlib.Path(logo_arg)
    if target == "admin":
        brand_admin(root, logo)
    elif target == "user":
        brand_user(root, logo)
    elif target == "api":
        brand_api(root)
    else:
        raise SystemExit(f"unknown target: {target}")


if __name__ == "__main__":
    main()
