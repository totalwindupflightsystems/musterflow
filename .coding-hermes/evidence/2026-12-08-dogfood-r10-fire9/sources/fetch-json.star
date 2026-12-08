def main():
    resp = http_get("http://127.0.0.1:20095/index.json")
    if resp["status"] != 200:
        print("unexpected status:", resp["status"])
        return
    data = json.decode(resp["body"])
    print("service:", data["service"])
    print("version:", data["version"])
    print("items:", len(data["items"]), ",".join(data["items"]))

main()
