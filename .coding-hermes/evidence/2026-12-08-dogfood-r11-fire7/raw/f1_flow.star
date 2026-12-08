def main():
    resp = http_get("http://127.0.0.1:20411/ok")
    print("status:", resp["status"])
    data = json.decode(resp["body"])
    print("decoded ok:", data["ok"])
    sleep(0.05)
    print("sleep returned")

main()
