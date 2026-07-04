#!/usr/bin/env python3
import json
import os
import pathlib
import urllib.request


BASE_URL = os.environ.get("BASE_URL", "https://shop.example.com").rstrip("/")
CREDENTIALS = pathlib.Path("/opt/bigtools/runtime/bootstrap-credentials.txt")


def read_credentials():
    values = {}
    for line in CREDENTIALS.read_text(encoding="utf-8").splitlines():
        if ": " in line:
            key, value = line.split(": ", 1)
            values[key] = value
    return values["Username"], values["Password"]


def request(path, payload=None, token=None):
    body = None if payload is None else json.dumps(payload).encode("utf-8")
    headers = {"Accept": "application/json"}
    if body is not None:
        headers["Content-Type"] = "application/json"
    if token:
        headers["Authorization"] = f"Bearer {token}"
    req = urllib.request.Request(
        f"{BASE_URL}{path}",
        data=body,
        headers=headers,
        method="GET" if payload is None else "PUT",
    )
    with urllib.request.urlopen(req, timeout=30) as response:
        result = json.loads(response.read().decode("utf-8"))
    if result.get("status_code") != 0:
        raise RuntimeError(f"{path}: {result.get('msg')}")
    return result.get("data")


def main():
    username, password = read_credentials()
    login_req = urllib.request.Request(
        f"{BASE_URL}/api/v1/admin/login",
        data=json.dumps({"username": username, "password": password}).encode("utf-8"),
        headers={"Content-Type": "application/json", "Accept": "application/json"},
        method="POST",
    )
    with urllib.request.urlopen(login_req, timeout=30) as response:
        login = json.loads(response.read().decode("utf-8"))
    if login.get("status_code") != 0:
        raise RuntimeError(f"login: {login.get('msg')}")
    token = login["data"]["token"]

    localized_description = {
        "zh-CN": "bigTools 安全、便捷的数字商品自动交付平台�?,
        "zh-TW": "bigTools 安全、便捷的數位商品自動交付平台�?,
        "en-US": "bigTools secure and convenient digital goods delivery.",
    }
    localized_title = {
        "zh-CN": "bigTools 数字商城",
        "zh-TW": "bigTools 數位商城",
        "en-US": "bigTools Digital Store",
    }
    empty_localized = {"zh-CN": "", "zh-TW": "", "en-US": ""}

    site_config = {
        "brand": {
            "site_name": "bigTools",
            "site_url": BASE_URL,
            "site_icon": "/bigtools-logo.png",
            "site_description": localized_description,
        },
        "currency": "CNY",
        "contact": {"telegram": "", "whatsapp": ""},
        "seo": {
            "title": localized_title,
            "keywords": {
                "zh-CN": "数字商品,自动发货,bigTools",
                "zh-TW": "數位商品,自動發貨,bigTools",
                "en-US": "digital goods,automatic delivery,bigTools",
            },
            "description": localized_description,
        },
        "about": {
            "hero": {"title": localized_title, "subtitle": localized_description},
            "introduction": localized_description,
            "services": {"title": empty_localized, "items": []},
            "contact": {"title": empty_localized, "text": empty_localized},
        },
        "legal": {"terms": empty_localized, "privacy": empty_localized},
        "scripts": [],
        "footer_links": [],
        "template_mode": "card",
    }

    updates = [
        {"key": "site_config", "value": site_config},
        {
            "key": "registration_config",
            "value": {
                "registration_enabled": True,
                "email_verification_enabled": False,
                "email_domain_allowlist_enabled": False,
                "allowed_email_domains": [],
            },
        },
        {
            "key": "order_config",
            "value": {"payment_expire_minutes": 15, "max_refund_days": 30},
        },
    ]
    for update in updates:
        request("/api/v1/admin/settings", update, token)

    public_config = request("/api/v1/public/config")
    configured_name = public_config.get("brand", {}).get("site_name")
    if configured_name != "bigTools":
        raise RuntimeError("public configuration verification failed")
    print(f"Configured site: {configured_name}")
    print("Compliance acknowledgement and payment channels intentionally left for the owner.")


if __name__ == "__main__":
    main()
