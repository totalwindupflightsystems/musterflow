def main():
    resp = http_get("http://127.0.0.1:20095/missing.json")
    print("get status:", resp["status"])
    if resp["status"] == 200:
        print("service:", json.decode(resp["body"])["service"])
    else:
        print("head of body:", resp["body"][:40])

    created = http_post("http://127.0.0.1:20095/items",
                        body=json.encode({"name": "delta"}),
                        headers={"Content-Type": "application/json"})
    print("post status:", created["status"])

main()
