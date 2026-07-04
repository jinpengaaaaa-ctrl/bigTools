#!/usr/bin/env python3
import json
import os
import pathlib
import urllib.request


BASE_URL = os.environ.get("BASE_URL", "https://shop.example.com").rstrip("/")
CREDENTIALS = pathlib.Path("/opt/bigtools/runtime/bootstrap-credentials.txt")


def api(path, method="GET", payload=None, token=None):
    data = None if payload is None else json.dumps(payload).encode("utf-8")
    headers = {"Accept": "application/json"}
    if data is not None:
        headers["Content-Type"] = "application/json"
    if token:
        headers["Authorization"] = f"Bearer {token}"
    req = urllib.request.Request(BASE_URL + path, data=data, headers=headers, method=method)
    with urllib.request.urlopen(req, timeout=30) as response:
        result = json.loads(response.read().decode("utf-8"))
    if result.get("status_code") != 0:
        raise RuntimeError(f"{path}: {result.get('msg')}")
    return result


def credentials():
    values = {}
    for line in CREDENTIALS.read_text(encoding="utf-8").splitlines():
        if ": " in line:
            key, value = line.split(": ", 1)
            values[key] = value
    return values["Username"], values["Password"]


def main():
    old_username, old_password = credentials()
    new_username = os.environ["NEW_ADMIN_USERNAME"]
    new_password = os.environ["NEW_ADMIN_PASSWORD"]
    login = api(
        "/api/v1/admin/login",
        method="POST",
        payload={"username": old_username, "password": old_password},
    )
    token = login["data"]["token"]
    admins = api("/api/v1/admin/authz/admins?page=1&page_size=100", token=token)
    current = next(
        (item for item in admins["data"] if item.get("username") == old_username),
        None,
    )
    if not current:
        raise RuntimeError("current administrator not found")
    api(
        f"/api/v1/admin/authz/admins/{current['id']}",
        method="PUT",
        payload={"username": new_username, "password": new_password, "is_super": True},
        token=token,
    )
    text = CREDENTIALS.read_text(encoding="utf-8")
    text = text.replace(f"Username: {old_username}", f"Username: {new_username}")
    text = text.replace(f"Password: {old_password}", f"Password: {new_password}")
    CREDENTIALS.write_text(text, encoding="utf-8")
    print(f"Administrator updated: {new_username}")


if __name__ == "__main__":
    main()
